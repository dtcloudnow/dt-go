package dtgo

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"github.com/google/go-querystring/query"
	"io"
	"net/http"
	"net/url"
	"reflect"
)

const (
	defaultBaseURL = "https://dev.cms.dt.net.tr/api/v1"
	contentType    = "application/json"
)

type Client struct {
	HTTPClient *http.Client
	BaseURL    *url.URL
	Token      string
	AccessKey  string
	SecretKey  string
	ServerId   string

	SSHKeys        SSHKeysService
	Auth           AuthService
	Region         RegionService
	FloatingIps    FloatingIpsService
	Backup         BackupService
	Flavor         FlavorsService
	Limit          LimitsService
	Network        NetworksService
	Router         RoutersService
	Image          ImagesService
	BackupPlan     BackupPlanService
	Volume         VolumesService
	Snapshot       SnapshotsService
	SecurityGroup  SecurityGroupsService
	VirtualMachine VirtualMachinesService
	LoadBalancer   LoadBalancersService
	VPN            VPNsService
	Kubernetes     KubernetesService
	Project        ProjectService

	headers map[string]string
}

type ErrorResponse struct {
	Message string
	RawBody any
}

func addOptions(s string, opt interface{}) (string, error) {
	v := reflect.ValueOf(opt)
	if v.Kind() == reflect.Ptr && v.IsNil() {
		return s, nil
	}

	origURL, err := url.Parse(s)
	if err != nil {
		return s, err
	}

	origValues := origURL.Query()
	newValues, err := query.Values(opt)
	if err != nil {
		return s, err
	}

	for k, v := range newValues {
		origValues[k] = v
	}

	origURL.RawQuery = origValues.Encode()
	return origURL.String(), nil
}

func New(httpClient *http.Client, opts ...ClientOpt) (*Client, error) {
	c := NewClient(httpClient)
	for _, opt := range opts {
		if err := opt(c); err != nil {
			return nil, err
		}
	}
	return c, nil
}

func NewClient(httpClient *http.Client) *Client {
	if httpClient == nil {
		httpClient = http.DefaultClient
	}

	baseURL, _ := url.Parse(defaultBaseURL)

	c := &Client{HTTPClient: httpClient, BaseURL: baseURL}

	c.SSHKeys = &SSHKeysServiceOp{client: c}
	c.Auth = &AuthServiceOp{client: c}
	c.Region = &RegionServiceOp{client: c}
	c.FloatingIps = &FloatingIpsServiceOp{client: c}
	c.Backup = &BackupServiceOp{client: c}
	c.Flavor = &FlavorsServiceOp{client: c}
	c.Limit = &LimitsServiceOp{client: c}
	c.Network = &NetworksServiceOp{client: c}
	c.Router = &RoutersServiceOp{client: c}
	c.Image = &ImagesServiceOp{client: c}
	c.BackupPlan = &BackupPlanServiceOp{client: c}
	c.Volume = &VolumesServiceOp{client: c}
	c.Snapshot = &SnapshotsServiceOp{client: c}
	c.SecurityGroup = &SecurityGroupsServiceOp{client: c}
	c.VirtualMachine = &VirtualMachinesServiceOp{client: c}
	c.LoadBalancer = &LoadBalancersServiceOp{client: c}
	c.VPN = &VPNsServiceOp{client: c}
	c.Kubernetes = &KubernetesServiceOp{client: c}
	c.Project = &ProjectServiceOp{client: c}

	c.headers = make(map[string]string)
	return c
}

type ClientOpt func(*Client) error

func SetBaseURL(bu string) ClientOpt {
	return func(c *Client) error {
		u, err := url.Parse(bu)
		if err != nil {
			return err
		}

		c.BaseURL = u
		return nil
	}
}

func SetRequestHeaders(headers map[string]string) ClientOpt {
	return func(c *Client) error {
		for k, v := range headers {
			c.headers[k] = v
		}
		return nil
	}
}

func SetToken(token string) ClientOpt {
	return func(c *Client) error {
		err := SetRequestHeaders(map[string]string{
			"x-auth": token,
		})(c)
		if err != nil {
			return err
		}
		return nil
	}
}

func SetApiKey(accessKey string, secretKey string) ClientOpt {
	return func(c *Client) error {
		err := SetRequestHeaders(map[string]string{
			"x-api-access-key": accessKey,
			"x-api-secret-key": secretKey,
		})(c)
		if err != nil {
			return err
		}
		return nil
	}
}

func (c *Client) NewRequest(ctx context.Context, method, urlStr string, body interface{}) (*http.Request, error) {
	fullURL := c.BaseURL.String() + urlStr
	if c.ServerId != "" {
		var err error
		fullURL, err = addOptions(fullURL, struct {
			ServerId string `url:"serverId"`
		}{
			ServerId: c.ServerId,
		})
		if err != nil {
			return nil, err
		}
	}

	u, err := url.Parse(fullURL)
	if err != nil {
		return nil, err
	}

	var req *http.Request
	switch method {
	case http.MethodGet, http.MethodHead, http.MethodOptions:
		req, err = http.NewRequestWithContext(ctx, method, u.String(), nil)
	default:
		buf := new(bytes.Buffer)
		if body != nil {
			err = json.NewEncoder(buf).Encode(body)
			if err != nil {
				return nil, err
			}
		}
		req, err = http.NewRequestWithContext(ctx, method, u.String(), buf)
		req.Header.Set("Content-Type", contentType)
	}

	if err != nil {
		return nil, err
	}

	req.Header.Set("Accept", contentType)

	//if c.Token != "" {
	//	err := SetToken(c.Token)(c)
	//	if err != nil {
	//		return nil, err
	//	}
	//}

	if c.AccessKey != "" && c.SecretKey != "" {
		err := SetApiKey(c.AccessKey, c.SecretKey)(c)
		if err != nil {
			return nil, err
		}
	}

	for k, v := range c.headers {
		req.Header.Add(k, v)
	}

	return req, nil
}

func UnmarshalJSON[T interface{}](resp string) (T, error) {
	var jsonData T
	err := json.Unmarshal([]byte(resp), &jsonData)
	if err != nil {
		return jsonData, fmt.Errorf("error unmarshaling JSON: %w", err)
	}

	return jsonData, nil
}

func (c *Client) Do(ctx context.Context, req *http.Request, v interface{}) (string, error) {
	resp, err := DoRequestWithClient(ctx, c.HTTPClient, req)
	if err != nil {
		return "", err
	}

	defer func() {
		const maxBodySlurpSize = 2 << 10
		if resp.ContentLength == -1 || resp.ContentLength <= maxBodySlurpSize {
			io.CopyN(io.Discard, resp.Body, maxBodySlurpSize)
		}
		if rerr := resp.Body.Close(); err == nil {
			err = rerr
		}
	}()

	err = CheckResponse(resp)
	if err != nil {
		return "", err
	}

	if resp.StatusCode != http.StatusNoContent && v != nil {
		if w, ok := v.(io.Writer); ok {
			_, err = io.Copy(w, resp.Body)
			if err != nil {
				return "", err
			}
		} else {
			err = json.NewDecoder(resp.Body).Decode(v)
			if err != nil {
				return "", err
			}
		}
	}
	response := StreamToString(resp.Body)
	return response, err
}

func DoRequest(ctx context.Context, req *http.Request) (*http.Response, error) {
	return DoRequestWithClient(ctx, http.DefaultClient, req)
}

func DoRequestWithClient(
	ctx context.Context,
	client *http.Client,
	req *http.Request) (*http.Response, error) {
	req = req.WithContext(ctx)
	return client.Do(req)
}

func extractErrorMessage(body any) string {

	if m, ok := body.(map[string]any); ok {
		if faultstring, ok := m["faultstring"].(string); ok {
			return faultstring
		}
		if errMsg, ok := m["errorMessage"].(string); ok {
			return errMsg
		}
		if details, ok := m["details"]; ok {

			if dMap, ok := details.(map[string]any); ok {
				if reason, ok := dMap["reason"].(string); ok {
					return reason
				}
			}

			if dStr, ok := details.(string); ok {
				return dStr
			}
		}
		if errors, ok := m["errors"].([]any); ok && len(errors) > 0 {
			if first, ok := errors[0].(map[string]any); ok {
				if title, ok := first["title"].(string); ok {
					return title
				}
			}
		}
		if inner, ok := m["error"]; ok {
			return extractErrorMessage(inner)
		}
		if msg, ok := m["message"].(string); ok {
			return msg
		}

		b, err := json.Marshal(m)
		if err == nil {
			return string(b)
		}
	}

	if s, ok := body.(string); ok {
		return s
	}

	return fmt.Sprintf("%v", body)
}

func (r *ErrorResponse) Error() string {
	return r.Message
}

func CheckResponse(r *http.Response) error {
	if c := r.StatusCode; c >= 200 && c <= 299 {
		return nil
	}
	defer r.Body.Close()

	data, err := io.ReadAll(r.Body)
	if err != nil {
		return &ErrorResponse{
			Message: fmt.Sprintf("response body read error: %v", err),
			RawBody: nil,
		}
	}

	if len(data) == 0 {
		return &ErrorResponse{
			Message: "<empty response body>",
			RawBody: nil,
		}
	}

	var parsedBody any
	if err := json.Unmarshal(data, &parsedBody); err != nil {

		return &ErrorResponse{
			Message: string(data),
			RawBody: string(data),
		}
	}

	return &ErrorResponse{
		Message: extractErrorMessage(parsedBody),
		RawBody: parsedBody,
	}
}
func PtrTo[T any](v T) *T {
	return &v
}

func StreamToString(stream io.Reader) string {
	buf := new(bytes.Buffer)
	_, _ = buf.ReadFrom(stream)
	return buf.String()
}

func StringToJSON(s string) map[string]interface{} {
	var result map[string]interface{}
	_ = json.Unmarshal([]byte(s), &result)
	return result
}
