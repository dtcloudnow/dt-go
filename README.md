# dt-go

Go client library for the [DT Cloud](https://console.dt.net.tr) API.

`dt-go` is the SDK that [`dtctl`](https://github.com/dtcloudnow/dt-cli), the DT Cloud
command line interface, and the DT Cloud Terraform provider are built on. It can also be
used on its own.

## Install

```sh
go get github.com/dtcloudnow/dt-go/v26
```

## Usage

Create a client with your API credentials and call a service:

```go
package main

import (
	"context"
	"fmt"
	"log"

	dtgo "github.com/dtcloudnow/dt-go/v26"
)

func main() {
	client, err := dtgo.New(nil, dtgo.SetApiKey("ACCESS_KEY", "SECRET_KEY"))
	if err != nil {
		log.Fatal(err)
	}

	regions, _, err := client.Region.ListRegions(context.Background())
	if err != nil {
		log.Fatal(err)
	}

	for _, r := range regions.Regions {
		fmt.Println(r.ID, r.Name)
	}
}
```

Create API keys at <https://console.dt.net.tr/keys/create>.

### Options

`New` takes any number of options:

| Option | Purpose |
|---|---|
| `SetApiKey(accessKey, secretKey)` | Credentials. Both are required. |
| `SetBaseURL(url)` | Point at a different API endpoint. Defaults to `https://console.dt.net.tr/api/v1`. |
| `SetRequestHeaders(map[string]string)` | Extra headers sent with every request. |

Passing `nil` as the first argument uses `http.DefaultClient`. Supply your own
`*http.Client` to control timeouts, proxies or transport.

## Services

Each resource is reached through a service on the client:

`Backup` · `BackupPlan` · `Flavor` · `FloatingIps` · `Image` · `Kubernetes` · `Limit` ·
`LoadBalancer` · `Network` · `Project` · `Region` · `Router` · `SSHKeys` · `SecurityGroup` ·
`Snapshot` · `VPN` · `VirtualMachine` · `Volume`

Service methods take a `context.Context` first and return the decoded response, the raw
response body as a string, and an error.

## Contributing

Development happens in DT Cloud's internal GitLab and is mirrored here. Pull requests
opened on GitHub cannot be merged, because the mirror overwrites this repository on every
sync. Please open an issue instead.

## License

Licensed under the Apache License 2.0. See [LICENSE](LICENSE).
