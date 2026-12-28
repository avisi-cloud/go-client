package acloudapi

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestCreateNodePoolSecurityUpdatesOnJoin(t *testing.T) {
	tests := []struct {
		name                  string
		securityUpdatesOnJoin NodePoolSecurityUpdatesOnJoin
		wantInBody            bool
	}{
		{
			name:                  "unset is omitted from the request body",
			securityUpdatesOnJoin: "",
			wantInBody:            false,
		},
		{
			name:                  "off",
			securityUpdatesOnJoin: NodePoolSecurityUpdatesOnJoinOff,
			wantInBody:            true,
		},
		{
			name:                  "install",
			securityUpdatesOnJoin: NodePoolSecurityUpdatesOnJoinInstall,
			wantInBody:            true,
		},
		{
			name:                  "install-and-reboot",
			securityUpdatesOnJoin: NodePoolSecurityUpdatesOnJoinInstallAndReboot,
			wantInBody:            true,
		},
		{
			name:                  "upgrade",
			securityUpdatesOnJoin: NodePoolSecurityUpdatesOnJoinUpgrade,
			wantInBody:            true,
		},
		{
			name:                  "upgrade-and-reboot",
			securityUpdatesOnJoin: NodePoolSecurityUpdatesOnJoinUpgradeAndReboot,
			wantInBody:            true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var requestBody map[string]any
			mux := http.NewServeMux()
			mux.HandleFunc("/api/v1/orgs/org1/clusters/env1/cluster1/pools", func(w http.ResponseWriter, r *http.Request) {
				body, err := io.ReadAll(r.Body)
				if err != nil {
					t.Errorf("failed to read request body: %v", err)
				}
				if err := json.Unmarshal(body, &requestBody); err != nil {
					t.Errorf("failed to unmarshal request body: %v", err)
				}
				w.Header().Set("Content-Type", "application/json")
				fmt.Fprintf(w, `{"id":1,"name":"pool1","securityUpdatesOnJoin":%q}`, NodePoolSecurityUpdatesOnJoinInstall)
			})
			server := httptest.NewServer(mux)
			defer server.Close()

			c := &clientImpl{RestyClient: NewRestyClient(nil, ClientOpts{APIUrl: server.URL})}
			cluster := Cluster{CustomerSlug: "org1", EnvironmentSlug: "env1", Slug: "cluster1"}
			nodePool, err := c.CreateNodePool(context.Background(), cluster, CreateNodePool{
				Name:                  "pool1",
				SecurityUpdatesOnJoin: tt.securityUpdatesOnJoin,
			})
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			got, inBody := requestBody["securityUpdatesOnJoin"]
			if inBody != tt.wantInBody {
				t.Fatalf("securityUpdatesOnJoin in request body = %v, want %v", inBody, tt.wantInBody)
			}
			if tt.wantInBody && got != string(tt.securityUpdatesOnJoin) {
				t.Fatalf("securityUpdatesOnJoin in request body = %v, want %v", got, tt.securityUpdatesOnJoin)
			}
			if nodePool.SecurityUpdatesOnJoin != NodePoolSecurityUpdatesOnJoinInstall {
				t.Fatalf("unexpected securityUpdatesOnJoin in response: %v", nodePool.SecurityUpdatesOnJoin)
			}
		})
	}
}

func TestUpdateNodePoolSecurityUpdatesOnJoinOmittedWhenUnset(t *testing.T) {
	var rawBody []byte
	mux := http.NewServeMux()
	mux.HandleFunc("/api/v1/orgs/org1/clusters/env1/cluster1/pools/1", func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			t.Errorf("failed to read request body: %v", err)
		}
		rawBody = body
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"id":1,"name":"pool1"}`)
	})
	server := httptest.NewServer(mux)
	defer server.Close()

	c := &clientImpl{RestyClient: NewRestyClient(nil, ClientOpts{APIUrl: server.URL})}
	cluster := Cluster{CustomerSlug: "org1", EnvironmentSlug: "env1", Slug: "cluster1"}
	nodePool, err := c.UpdateNodePool(context.Background(), cluster, 1, CreateNodePool{Name: "pool1"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if strings.Contains(string(rawBody), "securityUpdatesOnJoin") {
		t.Fatalf("expected securityUpdatesOnJoin to be omitted from request body, got: %s", rawBody)
	}
	if nodePool.SecurityUpdatesOnJoin != "" {
		t.Fatalf("unexpected securityUpdatesOnJoin in response: %v", nodePool.SecurityUpdatesOnJoin)
	}
}

func TestParseNodePoolSecurityUpdatesOnJoin(t *testing.T) {
	for _, securityUpdatesOnJoin := range AllNodePoolSecurityUpdatesOnJoin {
		t.Run(string(securityUpdatesOnJoin), func(t *testing.T) {
			got, err := ParseNodePoolSecurityUpdatesOnJoin(string(securityUpdatesOnJoin))
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != securityUpdatesOnJoin {
				t.Fatalf("ParseNodePoolSecurityUpdatesOnJoin() = %v, want %v", got, securityUpdatesOnJoin)
			}
		})
	}

	t.Run("api values", func(t *testing.T) {
		want := map[string]NodePoolSecurityUpdatesOnJoin{
			"OFF":                NodePoolSecurityUpdatesOnJoinOff,
			"INSTALL":            NodePoolSecurityUpdatesOnJoinInstall,
			"INSTALL_AND_REBOOT": NodePoolSecurityUpdatesOnJoinInstallAndReboot,
			"UPGRADE":            NodePoolSecurityUpdatesOnJoinUpgrade,
			"UPGRADE_AND_REBOOT": NodePoolSecurityUpdatesOnJoinUpgradeAndReboot,
		}
		if len(AllNodePoolSecurityUpdatesOnJoin) != len(want) {
			t.Fatalf("AllNodePoolSecurityUpdatesOnJoin has %d values, want %d", len(AllNodePoolSecurityUpdatesOnJoin), len(want))
		}
		for s, wantValue := range want {
			got, err := ParseNodePoolSecurityUpdatesOnJoin(s)
			if err != nil {
				t.Fatalf("ParseNodePoolSecurityUpdatesOnJoin(%q): unexpected error: %v", s, err)
			}
			if got != wantValue {
				t.Fatalf("ParseNodePoolSecurityUpdatesOnJoin(%q) = %v, want %v", s, got, wantValue)
			}
		}
	})

	t.Run("invalid", func(t *testing.T) {
		if _, err := ParseNodePoolSecurityUpdatesOnJoin("invalid"); err == nil {
			t.Fatal("expected error")
		}
	})
}

func TestCreateNodePoolRebootStrategy(t *testing.T) {
	tests := []struct {
		name               string
		nodeRebootStrategy NodePoolRebootStrategy
		wantInBody         bool
	}{
		{
			name:               "unset is omitted from the request body",
			nodeRebootStrategy: "",
			wantInBody:         false,
		},
		{
			name:               "kured",
			nodeRebootStrategy: NodePoolRebootStrategyKured,
			wantInBody:         true,
		},
		{
			name:               "replace",
			nodeRebootStrategy: NodePoolRebootStrategyReplace,
			wantInBody:         true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var requestBody map[string]any
			mux := http.NewServeMux()
			mux.HandleFunc("/api/v1/orgs/org1/clusters/env1/cluster1/pools", func(w http.ResponseWriter, r *http.Request) {
				body, err := io.ReadAll(r.Body)
				if err != nil {
					t.Errorf("failed to read request body: %v", err)
				}
				if err := json.Unmarshal(body, &requestBody); err != nil {
					t.Errorf("failed to unmarshal request body: %v", err)
				}
				w.Header().Set("Content-Type", "application/json")
				fmt.Fprintf(w, `{"id":1,"name":"pool1","nodeRebootStrategy":%q}`, NodePoolRebootStrategyReplace)
			})
			server := httptest.NewServer(mux)
			defer server.Close()

			c := &clientImpl{RestyClient: NewRestyClient(nil, ClientOpts{APIUrl: server.URL})}
			cluster := Cluster{CustomerSlug: "org1", EnvironmentSlug: "env1", Slug: "cluster1"}
			nodePool, err := c.CreateNodePool(context.Background(), cluster, CreateNodePool{
				Name:               "pool1",
				EnableNodeReboots:  true,
				NodeRebootStrategy: tt.nodeRebootStrategy,
			})
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			got, inBody := requestBody["nodeRebootStrategy"]
			if inBody != tt.wantInBody {
				t.Fatalf("nodeRebootStrategy in request body = %v, want %v", inBody, tt.wantInBody)
			}
			if tt.wantInBody && got != string(tt.nodeRebootStrategy) {
				t.Fatalf("nodeRebootStrategy in request body = %v, want %v", got, tt.nodeRebootStrategy)
			}
			if nodePool.NodeRebootStrategy != NodePoolRebootStrategyReplace {
				t.Fatalf("unexpected nodeRebootStrategy in response: %v", nodePool.NodeRebootStrategy)
			}
		})
	}
}

func TestUpdateNodePoolRebootStrategyOmittedWhenUnset(t *testing.T) {
	var rawBody []byte
	mux := http.NewServeMux()
	mux.HandleFunc("/api/v1/orgs/org1/clusters/env1/cluster1/pools/1", func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			t.Errorf("failed to read request body: %v", err)
		}
		rawBody = body
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"id":1,"name":"pool1"}`)
	})
	server := httptest.NewServer(mux)
	defer server.Close()

	c := &clientImpl{RestyClient: NewRestyClient(nil, ClientOpts{APIUrl: server.URL})}
	cluster := Cluster{CustomerSlug: "org1", EnvironmentSlug: "env1", Slug: "cluster1"}
	nodePool, err := c.UpdateNodePool(context.Background(), cluster, 1, CreateNodePool{Name: "pool1"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if strings.Contains(string(rawBody), "nodeRebootStrategy") {
		t.Fatalf("expected nodeRebootStrategy to be omitted from request body, got: %s", rawBody)
	}
	if nodePool.NodeRebootStrategy != "" {
		t.Fatalf("unexpected nodeRebootStrategy in response: %v", nodePool.NodeRebootStrategy)
	}
}

func TestCreateClusterNodePoolsNodeReboots(t *testing.T) {
	tests := []struct {
		name     string
		nodePool NodePools
		want     map[string]any
	}{
		{
			name:     "unset is omitted",
			nodePool: NodePools{Name: "pool1"},
			want:     map[string]any{},
		},
		{
			name: "replace",
			nodePool: NodePools{
				Name:               "pool1",
				EnableNodeReboots:  true,
				NodeRebootStrategy: NodePoolRebootStrategyReplace,
			},
			want: map[string]any{"enableNodeReboots": true, "nodeRebootStrategy": "REPLACE"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			body, err := json.Marshal(CreateCluster{NodePools: []NodePools{tt.nodePool}})
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			var request struct {
				NodePools []map[string]any `json:"nodePools"`
			}
			if err := json.Unmarshal(body, &request); err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			for _, key := range []string{"enableNodeReboots", "nodeRebootStrategy"} {
				got, inBody := request.NodePools[0][key]
				want, wantInBody := tt.want[key]
				if inBody != wantInBody || got != want {
					t.Fatalf("%s = %v (present: %v), want %v (present: %v)", key, got, inBody, want, wantInBody)
				}
			}
		})
	}
}

func TestParseNodePoolRebootStrategy(t *testing.T) {
	want := map[string]NodePoolRebootStrategy{
		"KURED":   NodePoolRebootStrategyKured,
		"REPLACE": NodePoolRebootStrategyReplace,
	}
	if len(AllNodePoolRebootStrategies) != len(want) {
		t.Fatalf("AllNodePoolRebootStrategies has %d values, want %d", len(AllNodePoolRebootStrategies), len(want))
	}
	for s, wantValue := range want {
		t.Run(s, func(t *testing.T) {
			got, err := ParseNodePoolRebootStrategy(s)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != wantValue {
				t.Fatalf("ParseNodePoolRebootStrategy(%q) = %v, want %v", s, got, wantValue)
			}
		})
	}

	t.Run("invalid", func(t *testing.T) {
		if _, err := ParseNodePoolRebootStrategy("invalid"); err == nil {
			t.Fatal("expected error")
		}
	})
}

func TestCreateNodePoolBootDisk(t *testing.T) {
	volumeSize := 80
	tests := []struct {
		name                     string
		bootDiskSource           NodePoolBootDiskSource
		volumeSize               *int
		wantBootDiskSourceInBody bool
		wantVolumeSizeInBody     bool
	}{
		{
			name:                     "unset is omitted from the request body",
			wantBootDiskSourceInBody: false,
			wantVolumeSizeInBody:     false,
		},
		{
			name:                     "volume with a custom size",
			bootDiskSource:           NodePoolBootDiskSourceVolume,
			volumeSize:               &volumeSize,
			wantBootDiskSourceInBody: true,
			wantVolumeSizeInBody:     true,
		},
		{
			name:                     "node-type-disk without a size",
			bootDiskSource:           NodePoolBootDiskSourceNodeTypeDisk,
			wantBootDiskSourceInBody: true,
			wantVolumeSizeInBody:     false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var requestBody map[string]any
			mux := http.NewServeMux()
			mux.HandleFunc("/api/v1/orgs/org1/clusters/env1/cluster1/pools", func(w http.ResponseWriter, r *http.Request) {
				body, err := io.ReadAll(r.Body)
				if err != nil {
					t.Errorf("failed to read request body: %v", err)
				}
				if err := json.Unmarshal(body, &requestBody); err != nil {
					t.Errorf("failed to unmarshal request body: %v", err)
				}
				w.Header().Set("Content-Type", "application/json")
				fmt.Fprintf(w, `{"id":1,"name":"pool1","bootDiskSource":%q,"volumeSize":80}`, NodePoolBootDiskSourceVolume)
			})
			server := httptest.NewServer(mux)
			defer server.Close()

			c := &clientImpl{RestyClient: NewRestyClient(nil, ClientOpts{APIUrl: server.URL})}
			cluster := Cluster{CustomerSlug: "org1", EnvironmentSlug: "env1", Slug: "cluster1"}
			nodePool, err := c.CreateNodePool(context.Background(), cluster, CreateNodePool{
				Name:           "pool1",
				BootDiskSource: tt.bootDiskSource,
				VolumeSize:     tt.volumeSize,
			})
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			gotBootDiskSource, inBody := requestBody["bootDiskSource"]
			if inBody != tt.wantBootDiskSourceInBody {
				t.Fatalf("bootDiskSource in request body = %v, want %v", inBody, tt.wantBootDiskSourceInBody)
			}
			if tt.wantBootDiskSourceInBody && gotBootDiskSource != string(tt.bootDiskSource) {
				t.Fatalf("bootDiskSource in request body = %v, want %v", gotBootDiskSource, tt.bootDiskSource)
			}
			gotVolumeSize, inBody := requestBody["volumeSize"]
			if inBody != tt.wantVolumeSizeInBody {
				t.Fatalf("volumeSize in request body = %v, want %v", inBody, tt.wantVolumeSizeInBody)
			}
			if tt.wantVolumeSizeInBody && gotVolumeSize != float64(*tt.volumeSize) {
				t.Fatalf("volumeSize in request body = %v, want %v", gotVolumeSize, *tt.volumeSize)
			}
			if nodePool.BootDiskSource != NodePoolBootDiskSourceVolume {
				t.Fatalf("unexpected bootDiskSource in response: %v", nodePool.BootDiskSource)
			}
			if nodePool.VolumeSize == nil || *nodePool.VolumeSize != 80 {
				t.Fatalf("unexpected volumeSize in response: %v", nodePool.VolumeSize)
			}
		})
	}
}

func TestUpdateNodePoolBootDiskOmittedWhenUnset(t *testing.T) {
	var rawBody []byte
	mux := http.NewServeMux()
	mux.HandleFunc("/api/v1/orgs/org1/clusters/env1/cluster1/pools/1", func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			t.Errorf("failed to read request body: %v", err)
		}
		rawBody = body
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"id":1,"name":"pool1","bootDiskSource":null,"volumeSize":null}`)
	})
	server := httptest.NewServer(mux)
	defer server.Close()

	c := &clientImpl{RestyClient: NewRestyClient(nil, ClientOpts{APIUrl: server.URL})}
	cluster := Cluster{CustomerSlug: "org1", EnvironmentSlug: "env1", Slug: "cluster1"}
	nodePool, err := c.UpdateNodePool(context.Background(), cluster, 1, CreateNodePool{Name: "pool1"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if strings.Contains(string(rawBody), "bootDiskSource") || strings.Contains(string(rawBody), "volumeSize") {
		t.Fatalf("expected bootDiskSource and volumeSize to be omitted from request body, got: %s", rawBody)
	}
	if nodePool.BootDiskSource != "" {
		t.Fatalf("unexpected bootDiskSource in response: %v", nodePool.BootDiskSource)
	}
	if nodePool.VolumeSize != nil {
		t.Fatalf("unexpected volumeSize in response: %v", *nodePool.VolumeSize)
	}
}

func TestParseNodePoolBootDiskSource(t *testing.T) {
	for _, bootDiskSource := range AllNodePoolBootDiskSources {
		t.Run(string(bootDiskSource), func(t *testing.T) {
			got, err := ParseNodePoolBootDiskSource(string(bootDiskSource))
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != bootDiskSource {
				t.Fatalf("ParseNodePoolBootDiskSource() = %v, want %v", got, bootDiskSource)
			}
		})
	}

	for _, invalid := range []string{"invalid", "VOLUME", "NODE_TYPE_DISK", "NETWORK_VOLUME"} {
		t.Run(invalid, func(t *testing.T) {
			if _, err := ParseNodePoolBootDiskSource(invalid); err == nil {
				t.Fatal("expected error")
			}
		})
	}
}
