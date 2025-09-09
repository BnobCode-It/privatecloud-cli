package envconfig

import (
	"os"
	"testing"

	"github.com/AlphaSense-Engineering/privatecloud-cli/pkg/cloud"
	"github.com/stretchr/testify/assert"
)

func TestEnvConfig_OIDCURL(t *testing.T) {
	testCases := []struct {
		name      string
		envConfig *EnvConfig
		want      string
		wantPanic bool
	}{
		{
			name: "AWS provider",
			envConfig: &EnvConfig{
				Spec: Spec{
					CloudSpec: CloudSpec{
						Provider: string(cloud.AWS),
						AWS: &AWSSpec{
							OIDCURL: "https://oidc.eks.us-west-2.amazonaws.com/id/test",
						},
					},
				},
			},
			want: "https://oidc.eks.us-west-2.amazonaws.com/id/test",
		},
		{
			name: "Azure provider",
			envConfig: &EnvConfig{
				Spec: Spec{
					CloudSpec: CloudSpec{
						Provider: string(cloud.Azure),
						Azure: &AzureSpec{
							OIDCURL: "https://example.oic.prod-aks.azure.com/test/",
						},
					},
				},
			},
			want: "https://example.oic.prod-aks.azure.com/test/",
		},
		{
			name: "Unsupported provider",
			envConfig: &EnvConfig{
				Spec: Spec{
					CloudSpec: CloudSpec{
						Provider: "unsupported",
					},
				},
			},
			wantPanic: true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			if tc.wantPanic {
				assert.Panics(t, func() {
					tc.envConfig.OIDCURL()
				})
				return
			}

			result := tc.envConfig.OIDCURL()
			assert.Equal(t, tc.want, result)
		})
	}
}

func TestNewFromBytes(t *testing.T) {
	testCases := []struct {
		name    string
		data    []byte
		wantErr bool
		wantNil bool
	}{
		{
			name: "Valid EnvConfig YAML",
			data: []byte(`
kind: EnvConfig
apiVersion: v1
name: test-config
spec:
  clientID: test-client
  clusterName: test-cluster
  domainName: example.com
  installID: test-install
  version: v1.0.0
  cloudSpec:
    provider: aws
    cloudZone: us-west-2
    aws:
      accountID: "123456789012"
      oidcUrl: "https://oidc.eks.us-west-2.amazonaws.com/id/test"
`),
			wantErr: false,
			wantNil: false,
		},
		{
			name: "Invalid YAML",
			data: []byte(`
invalid: yaml: content
  - missing
    proper: structure
`),
			wantErr: true,
			wantNil: true,
		},
		{
			name: "Valid YAML but wrong kind",
			data: []byte(`
kind: ConfigMap
apiVersion: v1
metadata:
  name: test-config
data:
  key: value
`),
			wantErr: true,
			wantNil: true,
		},
		{
			name: "Empty data",
			data: []byte(""),
			wantErr: true,
			wantNil: true,
		},
		{
			name: "Multiple documents with EnvConfig",
			data: []byte(`
kind: ConfigMap
apiVersion: v1
metadata:
  name: other-config
---
kind: EnvConfig
apiVersion: v1
name: test-config
spec:
  clientID: test-client
  clusterName: test-cluster
  domainName: example.com
  installID: test-install
  version: v1.0.0
  cloudSpec:
    provider: azure
    cloudZone: eastus
    azure:
      clientID: azure-client-id
      resourceGroup: test-rg
      subscriptionID: sub-id
      tenantID: tenant-id
      oidcUrl: "https://example.oic.prod-aks.azure.com/test/"
`),
			wantErr: false,
			wantNil: false,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result, err := NewFromBytes(tc.data)

			if tc.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}

			if tc.wantNil {
				assert.Nil(t, result)
			} else {
				assert.NotNil(t, result)
				assert.Equal(t, "EnvConfig", result.Kind)
			}
		})
	}
}

func TestNewFromPath(t *testing.T) {
	testCases := []struct {
		name     string
		setup    func() (string, func())
		wantErr  bool
		wantNil  bool
	}{
		{
			name: "Valid file",
			setup: func() (string, func()) {
				content := `
kind: EnvConfig
apiVersion: v1
name: test-config
spec:
  clientID: test-client
  clusterName: test-cluster
  domainName: example.com
  installID: test-install
  version: v1.0.0
  cloudSpec:
    provider: gcp
    cloudZone: us-central1
    gcp:
      projectID: test-project
      projectNumber: "123456789"
`
				tmpFile, err := os.CreateTemp("", "envconfig-test-*.yaml")
				if err != nil {
					t.Fatal(err)
				}
				
				if _, err := tmpFile.Write([]byte(content)); err != nil {
					t.Fatal(err)
				}
				tmpFile.Close()

				return tmpFile.Name(), func() { os.Remove(tmpFile.Name()) }
			},
			wantErr: false,
			wantNil: false,
		},
		{
			name: "Non-existent file",
			setup: func() (string, func()) {
				return "/non/existent/file.yaml", func() {}
			},
			wantErr: true,
			wantNil: true,
		},
		{
			name: "Invalid YAML file",
			setup: func() (string, func()) {
				content := `invalid yaml content`
				tmpFile, err := os.CreateTemp("", "envconfig-test-*.yaml")
				if err != nil {
					t.Fatal(err)
				}
				
				if _, err := tmpFile.Write([]byte(content)); err != nil {
					t.Fatal(err)
				}
				tmpFile.Close()

				return tmpFile.Name(), func() { os.Remove(tmpFile.Name()) }
			},
			wantErr: true,
			wantNil: true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			path, cleanup := tc.setup()
			defer cleanup()

			result, err := NewFromPath(path)

			if tc.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}

			if tc.wantNil {
				assert.Nil(t, result)
			} else {
				assert.NotNil(t, result)
				assert.Equal(t, "EnvConfig", result.Kind)
			}
		})
	}
}

func TestEnvConfigStructures(t *testing.T) {
	t.Run("AWSSpec structure", func(t *testing.T) {
		spec := AWSSpec{
			AccountID: "123456789012",
			OIDCURL:   "https://oidc.eks.us-west-2.amazonaws.com/id/test",
		}
		assert.Equal(t, "123456789012", spec.AccountID)
		assert.Equal(t, "https://oidc.eks.us-west-2.amazonaws.com/id/test", spec.OIDCURL)
	})

	t.Run("AzureSpec structure", func(t *testing.T) {
		spec := AzureSpec{
			ClientID:       "azure-client-id",
			ResourceGroup:  "test-rg",
			SubscriptionID: "sub-id",
			TenantID:       "tenant-id",
			OIDCURL:        "https://example.oic.prod-aks.azure.com/test/",
		}
		assert.Equal(t, "azure-client-id", spec.ClientID)
		assert.Equal(t, "test-rg", spec.ResourceGroup)
		assert.Equal(t, "sub-id", spec.SubscriptionID)
		assert.Equal(t, "tenant-id", spec.TenantID)
		assert.Equal(t, "https://example.oic.prod-aks.azure.com/test/", spec.OIDCURL)
	})

	t.Run("GCPSpec structure", func(t *testing.T) {
		spec := GCPSpec{
			ProjectID:     "test-project",
			ProjectNumber: "123456789",
		}
		assert.Equal(t, "test-project", spec.ProjectID)
		assert.Equal(t, "123456789", spec.ProjectNumber)
	})
}
