// Podplane <https://podplane.dev>
// Copyright The Podplane Authors
// SPDX-License-Identifier: Apache-2.0

package defaults

import (
	"encoding/json"
	"slices"
	"testing"

	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	rbacv1 "k8s.io/api/rbac/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// TestPipeline verifies the built-in pipeline can parse its rules and run a
// representative JSON transform.
func TestPipeline(t *testing.T) {
	t.Parallel()
	p := Pipeline()
	include, err := p.IncludeRules("none")
	if err != nil {
		t.Fatalf("IncludeRules(none): %v", err)
	}
	if len(include.Prefixes) == 0 {
		t.Fatal("default include rules should have prefixes")
	}
	exclude, err := p.ExcludeRules("none")
	if err != nil {
		t.Fatalf("ExcludeRules(none): %v", err)
	}
	if len(exclude.Prefixes) == 0 {
		t.Fatal("default exclude rules should have prefixes")
	}
	if !include.Matches("/registry/services/specs/default/kubernetes") {
		t.Fatal("default include rules should match the Kubernetes Service spec")
	}
	if !include.Matches("_netsy") {
		t.Fatal("default include rules should match Netsy's initial record")
	}
	if !include.Matches("/registry/ipaddresses/198.19.255.254") || !include.Matches("/registry/ipaddresses/fdc6::ffff") {
		t.Fatal("default include rules should match static service IPAddress records")
	}
	if include.Matches("/registry/ipaddresses/198.18.5.149") {
		t.Fatal("default include rules should not match generated IPAddress records")
	}
	if !include.Matches("/registry/serviceaccounts/default/default") {
		t.Fatal("default include rules should keep the bootstrap ServiceAccount")
	}
	if include.Matches("/registry/serviceaccounts/default/example-app") {
		t.Fatal("default include rules should not capture application ServiceAccounts")
	}
	if !exclude.Matches("/registry/events/default/example") {
		t.Fatal("default exclude rules should match Kubernetes events")
	}
	if !exclude.Matches("/registry/secrets/platform-secrets-store-csi-provider-openbao/openbao-csi-provider-hmac-key") {
		t.Fatal("default exclude rules should match generated OpenBao HMAC Secret")
	}

	minimalInclude, err := p.IncludeRules("minimal")
	if err != nil {
		t.Fatalf("minimal IncludeRules: %v", err)
	}
	minimalExclude, err := p.ExcludeRules("minimal")
	if err != nil {
		t.Fatalf("minimal ExcludeRules: %v", err)
	}
	if !minimalInclude.Matches("/registry/helm.toolkit.fluxcd.io/helmreleases/platform-fluxcd/fluxcd") {
		t.Fatal("minimal include rules should match core Flux HelmRelease")
	}
	for _, key := range []string{
		"/registry/runtimeclasses/gvisor",
		"/registry/runtimeclasses/runc",
		"/registry/mutatingadmissionpolicies/platform-runtime-class-default-map",
		"/registry/mutatingadmissionpolicybindings/platform-runtime-class-default-mapb",
		"/registry/validatingadmissionpolicies/platform-runtime-class-vap",
		"/registry/validatingadmissionpolicybindings/platform-runtime-class-vapb",
	} {
		// Restored Pods must be admitted under the full runtime policy.
		if !minimalInclude.Matches(key) || minimalExclude.Matches(key) {
			t.Fatalf("minimal seed rules should keep runtime policy record %s", key)
		}
	}
	if minimalInclude.Matches("/registry/helm.toolkit.fluxcd.io/helmreleases/platform-envoy-gateway/envoy-gateway") {
		t.Fatal("minimal include rules should not match addon HelmRelease")
	}
	if !minimalExclude.Matches("/registry/helm.toolkit.fluxcd.io/helmreleases/platform-envoy-gateway/envoy-gateway") {
		t.Fatal("minimal exclude rules should drop platform addon Flux resources")
	}
	agenticInclude, err := p.IncludeRules("agentic")
	if err != nil {
		t.Fatalf("agentic IncludeRules: %v", err)
	}
	agenticExclude, err := p.ExcludeRules("agentic")
	if err != nil {
		t.Fatalf("agentic ExcludeRules: %v", err)
	}
	if !agenticInclude.Matches("/registry/helm.toolkit.fluxcd.io/helmreleases/platform-envoy-gateway/envoy-gateway") {
		t.Fatal("agentic include rules should match addon HelmRelease")
	}
	if !agenticInclude.Matches("/registry/gateway.envoyproxy.io/envoyproxies/platform-envoy-gateway/platform-envoy-gateway") {
		t.Fatal("agentic include rules should match EnvoyProxy records")
	}
	if !agenticExclude.Matches("/registry/secrets/platform-envoy-gateway/bundle-9464ba90046c9f91c931fcb4") {
		t.Fatal("agentic exclude rules should drop domain-specific Envoy SDS Secrets")
	}
	if !agenticExclude.Matches("/registry/secrets/platform-envoy-gateway/node") {
		t.Fatal("agentic exclude rules should drop node Envoy SDS Secret")
	}
	if !agenticInclude.Matches("/registry/helm.toolkit.fluxcd.io/helmreleases/platform-podplane-operator/podplane-operator") {
		t.Fatal("agentic include rules should match podplane-operator HelmRelease")
	}
	if !agenticInclude.Matches("/registry/helm.toolkit.fluxcd.io/helmreleases/platform-cluster/podplane-operator-crds") {
		t.Fatal("agentic include rules should match podplane-operator CRD HelmRelease")
	}
	if !agenticInclude.Matches("/registry/helm.toolkit.fluxcd.io/helmreleases/platform-secrets-store-csi-driver/secrets-store-csi-driver") {
		t.Fatal("agentic include rules should match Secrets Store CSI Driver HelmRelease")
	}
	if !agenticInclude.Matches("/registry/helm.toolkit.fluxcd.io/helmreleases/platform-cluster/secrets-store-csi-driver-crds") {
		t.Fatal("agentic include rules should match Secrets Store CSI Driver CRD HelmRelease")
	}
	if !agenticInclude.Matches("/registry/helm.toolkit.fluxcd.io/helmreleases/platform-secrets-store-csi-provider-openbao/secrets-store-csi-provider-openbao") {
		t.Fatal("agentic include rules should match Secrets Store CSI provider HelmReleases")
	}
	if !agenticInclude.Matches("/registry/helm.toolkit.fluxcd.io/helmreleases/platform-zot-registry/zot-registry") {
		t.Fatal("agentic include rules should match zot-registry HelmRelease")
	}
	if !agenticInclude.Matches("/registry/roles/platform-agent-sandbox/agent-sandbox-controller") {
		t.Fatal("agentic include rules should match agent-sandbox namespaced Role")
	}
	if !agenticInclude.Matches("/registry/rolebindings/platform-agent-sandbox/agent-sandbox-controller") {
		t.Fatal("agentic include rules should match agent-sandbox namespaced RoleBinding")
	}
	if !agenticInclude.Matches("/registry/secrets.podplane.dev/secretproviderbindings/platform-aok/aok-source-controller") {
		t.Fatal("agentic include rules should match SecretProviderBinding records")
	}
	if !agenticInclude.Matches("/registry/secrets-api.podplane.dev/secretproviderkeyspaces/platform-aok/aws-secrets-manager.aok-source-controller") {
		t.Fatal("agentic include rules should match SecretProviderKeyspace records")
	}
	for _, key := range []string{
		"/registry/namespaces/platform-secrets-store-csi-provider-openbao",
		"/registry/serviceaccounts/platform-secrets-store-csi-provider-openbao/platform-secrets-store-csi-provider-openbao-csi-provider",
		"/registry/configmaps/platform-secrets-store-csi-provider-openbao/platform-secrets-store-csi-provider-openbao-csi-provider-agent-config",
		"/registry/configmaps/platform-secrets-store-csi-provider-openbao/podplane-secrets-provider-ca-local-fakevault",
		"/registry/roles/platform-secrets-store-csi-provider-openbao/platform-secrets-store-csi-provider-openbao-csi-provider-role",
		"/registry/rolebindings/platform-secrets-store-csi-provider-openbao/platform-secrets-store-csi-provider-openbao-csi-provider-rolebinding",
		"/registry/daemonsets/platform-secrets-store-csi-provider-openbao/platform-secrets-store-csi-provider-openbao-csi-provider",
	} {
		if !agenticInclude.Matches(key) {
			t.Fatalf("agentic include rules should match OpenBao provider record %q", key)
		}
	}
	openBaoHMACKey := "/registry/secrets/platform-secrets-store-csi-provider-openbao/openbao-csi-provider-hmac-key"
	if !agenticInclude.Matches(openBaoHMACKey) || !agenticExclude.Matches(openBaoHMACKey) {
		t.Fatal("agentic rules should match and then exclude the generated OpenBao HMAC Secret")
	}
	if agenticExclude.Matches("/registry/helm.toolkit.fluxcd.io/helmreleases/platform-envoy-gateway/envoy-gateway") {
		t.Fatal("agentic exclude rules should not inherit minimal addon excludes")
	}
	if !agenticExclude.Matches("/registry/daemonsets/platform-envoy-gateway/platform-envoy-gateway") {
		t.Fatal("agentic exclude rules should drop the generated Envoy data-plane DaemonSet")
	}
	if exclude.Matches("/registry/daemonsets/platform-envoy-gateway/platform-envoy-gateway") {
		t.Fatal("default exclude rules should retain the Envoy data-plane DaemonSet")
	}
	if !minimalExclude.Matches("/registry/helm.toolkit.fluxcd.io/helmreleases/platform-podplane-operator/podplane-operator") {
		t.Fatal("minimal exclude rules should drop podplane-operator HelmRelease")
	}
	if !minimalExclude.Matches("/registry/helm.toolkit.fluxcd.io/helmreleases/platform-cluster/podplane-operator-crds") {
		t.Fatal("minimal exclude rules should drop podplane-operator CRD HelmRelease")
	}
	if !minimalExclude.Matches("/registry/helm.toolkit.fluxcd.io/helmreleases/platform-cluster/secrets-store-csi-driver-crds") {
		t.Fatal("minimal exclude rules should drop Secrets Store CSI Driver CRD HelmRelease")
	}
	if !minimalExclude.Matches("/registry/helm.toolkit.fluxcd.io/helmreleases/platform-secrets-store-csi-provider-openbao/secrets-store-csi-provider-openbao") {
		t.Fatal("minimal exclude rules should drop Secrets Store CSI provider HelmReleases")
	}
	if !minimalExclude.Matches("/registry/helm.toolkit.fluxcd.io/helmreleases/platform-zot-registry/zot-registry") {
		t.Fatal("minimal exclude rules should drop zot-registry HelmRelease")
	}
	if !minimalExclude.Matches("/registry/secrets-store.csi.x-k8s.io/secretproviderclasses/platform-aok/aok-source-controller") {
		t.Fatal("minimal exclude rules should drop generated SecretProviderClass records")
	}
	if !minimalExclude.Matches("/registry/secrets.podplane.dev/secretproviderbindings/platform-aok/aok-source-controller") {
		t.Fatal("minimal exclude rules should drop SecretProviderBinding records")
	}
	if !minimalExclude.Matches("/registry/secrets-api.podplane.dev/secretproviderkeyspaces/platform-aok/aws-secrets-manager.aok-source-controller") {
		t.Fatal("minimal exclude rules should drop SecretProviderKeyspace records")
	}
	if !minimalExclude.Matches("/registry/apiregistration.k8s.io/apiservices/v1beta1.secrets-api.podplane.dev") {
		t.Fatal("minimal exclude rules should drop Podplane secrets APIService records")
	}
	if !minimalExclude.Matches("/registry/validatingadmissionpolicies/platform-podplane-operator-spc-restriction-vap") {
		t.Fatal("minimal exclude rules should drop pod-side SecretProviderClass admission policy records")
	}
	if !minimalExclude.Matches("/registry/clusterroles/platform-secrets-store-csi-provider-openbao-csi-provider-clusterrole") {
		t.Fatal("minimal exclude rules should drop Secrets Store CSI provider ClusterRoles")
	}
	if !minimalExclude.Matches("/registry/clusterrolebindings/platform-secrets-store-csi-provider-openbao-csi-provider-clusterrolebinding") {
		t.Fatal("minimal exclude rules should drop Secrets Store CSI provider ClusterRoleBindings")
	}
	if !minimalExclude.Matches("/registry/csidrivers/secrets-store.csi.k8s.io") {
		t.Fatal("minimal exclude rules should drop Secrets Store CSI Driver CSIDriver records")
	}
	if !minimalExclude.Matches("/registry/validatingadmissionpolicies/platform-deny-editor-shell-vap") {
		t.Fatal("minimal exclude rules should drop editor shell admission policies")
	}
	if !minimalExclude.Matches("/registry/validatingadmissionpolicybindings/platform-deny-editor-shell-vapb") {
		t.Fatal("minimal exclude rules should drop editor shell admission policy bindings")
	}

	value := []byte(`{"apiVersion":"v1","kind":"Service","spec":{"clusterIP":"198.18.0.1","clusterIPs":["198.18.0.1"],"ipFamilies":["IPv4"],"ipFamilyPolicy":"SingleStack"}}`)
	got, err := p.Transforms("none").TransformValue([]byte("/registry/services/specs/default/kubernetes"), value)
	if err != nil {
		t.Fatalf("TransformValue: %v", err)
	}
	var service map[string]any
	if err := json.Unmarshal(got, &service); err != nil {
		t.Fatalf("decode transformed service: %v", err)
	}
	spec := service["spec"].(map[string]any)
	if spec["ipFamilyPolicy"] != "PreferDualStack" {
		t.Fatalf("ipFamilyPolicy = %v, want PreferDualStack", spec["ipFamilyPolicy"])
	}
	clusterIPs := spec["clusterIPs"].([]any)
	if len(clusterIPs) != 2 || clusterIPs[0] != "198.18.0.1" || clusterIPs[1] != "fdc6::1" {
		t.Fatalf("clusterIPs = %#v, want default IPv4 and IPv6", clusterIPs)
	}
}

func TestTransformsRemoveComponentsGitSecretRef(t *testing.T) {
	t.Parallel()

	value := []byte(`{"apiVersion":"source.toolkit.fluxcd.io/v1","kind":"GitRepository","metadata":{"name":"podplane-components"},"spec":{"url":"https://github.com/podplane/components.git","secretRef":{"name":"podplane-components-git"},"ref":{"branch":"main"}}}`)
	got, err := Transforms.TransformValue([]byte("/registry/source.toolkit.fluxcd.io/gitrepositories/platform-components/podplane-components"), value)
	if err != nil {
		t.Fatalf("TransformValue(GitRepository): %v", err)
	}
	var obj map[string]any
	if err := json.Unmarshal(got, &obj); err != nil {
		t.Fatalf("decode transformed GitRepository: %v", err)
	}
	spec := obj["spec"].(map[string]any)
	if _, ok := spec["secretRef"]; ok {
		t.Fatalf("components GitRepository secretRef was not removed: %s", got)
	}
}

func TestTransformsRemoveSecretsProviderValues(t *testing.T) {
	t.Parallel()

	value := []byte(`{"apiVersion":"helm.toolkit.fluxcd.io/v2","kind":"HelmRelease","metadata":{"name":"platform-components"},"spec":{"values":{"platform":{"components":{"values":{
		"podplane-operator":{"podplane":{"operator":{"config":{
			"cluster":{"id":"cluster"},
			"secrets":{"defaultProvider":"local-fakevault","keyRotation":"6h","providers":{"local-fakevault":{"kind":"openbao","address":"https://10.0.0.1:19443/vault/cluster","caCert":"cert"},"production-vault":{"kind":"vault","address":"https://vault.example.com"}}}
		}}}},
		"secrets-store-csi-provider-openbao":{"podplane":{"secrets":{"providers":{"local-fakevault":{"caCert":"cert"}}}}}
	}}}}}}`)
	got, err := Transforms.TransformValue([]byte("/registry/helm.toolkit.fluxcd.io/helmreleases/platform-components/platform-components"), value)
	if err != nil {
		t.Fatalf("TransformValue(platform-components): %v", err)
	}
	var obj map[string]any
	if err := json.Unmarshal(got, &obj); err != nil {
		t.Fatalf("decode transformed HelmRelease: %v", err)
	}
	componentValues := obj["spec"].(map[string]any)["values"].(map[string]any)["platform"].(map[string]any)["components"].(map[string]any)["values"].(map[string]any)
	config := componentValues["podplane-operator"].(map[string]any)["podplane"].(map[string]any)["operator"].(map[string]any)["config"].(map[string]any)
	if _, ok := config["cluster"]; ok {
		t.Fatalf("operator cluster identity was not removed: %s", got)
	}
	secrets := config["secrets"].(map[string]any)
	if len(secrets) != 1 || secrets["keyRotation"] != "6h" {
		t.Fatalf("bootstrap secrets not cleaned or other config changed: %s", got)
	}
	if _, ok := componentValues["secrets-store-csi-provider-openbao"]; ok {
		t.Fatalf("empty OpenBao provider values were not pruned: %s", got)
	}
}

// TestTransformsResetCapturedClusterState checks every record that names the
// captured cluster's identity or Secrets providers keeps its other settings
// but loses the operator's cluster block, Zot's registry hostname and bearer
// auth and storage, the Agent Router trust domain, the providers, their CA
// certificates, the CA volumes mounted from them, the component image mirror,
// CoreDNS static records, and ingress domains and listeners.
func TestTransformsResetCapturedClusterState(t *testing.T) {
	t.Parallel()

	caVolumes := `"csi":{"volumes":[{"name":"provider-ca-local-fakevault","configMap":{"name":"podplane-secrets-provider-ca-local-fakevault"}},{"name":"extra"}],"volumeMounts":[{"name":"provider-ca-local-fakevault","mountPath":"/var/run/podplane/secrets-providers/local-fakevault"}]}`
	tests := []struct {
		name, key, value, want string
	}{
		{
			name:  "platform-components",
			key:   "/registry/helm.toolkit.fluxcd.io/helmreleases/platform-components/platform-components",
			value: `{"apiVersion":"helm.toolkit.fluxcd.io/v2","kind":"HelmRelease","spec":{"values":{"platform":{"components":{"imageMirror":{"enabled":true,"hostname":"default-registry.local","prefix":"mirror"},"helmRelease":{"interval":"10m"},"values":{"secrets-store-csi-provider-openbao":{"openbao":{` + caVolumes + `,"enabled":true},"podplane":{"secrets":{"providers":{"local-fakevault":{"caCert":"cert"}}}}},"secrets-store-csi-provider-vault":{"vault":{"csi":{"volumes":[{"name":"provider-ca-team"}]}}},"zot-registry":{"platform":{"zotRegistry":{"registryHostname":"default-registry.local","logLevel":"debug","oidc":{"issuer":"https://oidc.localhost:52440/oidc","audience":"default"},"storage":{"endpoint":"http://10.0.2.2:52439/s3/cache","accessKeyID":"test"}}}},"agent-router":{"platform":{"agentRouter":{"spiffeTrustDomain":"default.k8s.localhost","envoyProxy":{"image":"envoy"}}}},"coredns":{"platform":{"coredns":{"staticRecords":{"host.podplane.internal":["10.0.2.2"]},"replicas":2}}},"envoy-gateway":{"platform":{"envoyGateway":{"ingress":{"enabled":true,"domains":[{"apex":"default.localhost"}]}}}}}}}}}}`,
			want:  `{"apiVersion":"helm.toolkit.fluxcd.io/v2","kind":"HelmRelease","spec":{"values":{"platform":{"components":{"helmRelease":{"interval":"10m"},"values":{"secrets-store-csi-provider-openbao":{"openbao":{"csi":{"volumes":[{"name":"extra"}]},"enabled":true}},"zot-registry":{"platform":{"zotRegistry":{"logLevel":"debug"}}},"agent-router":{"platform":{"agentRouter":{"envoyProxy":{"image":"envoy"}}}},"coredns":{"platform":{"coredns":{"replicas":2}}},"envoy-gateway":{"platform":{"envoyGateway":{"ingress":{"enabled":true}}}}}}}}}}`,
		},
		{
			name:  "mirrored chart values",
			key:   "/registry/helm.toolkit.fluxcd.io/helmreleases/platform-secrets-store-csi-provider-openbao/secrets-store-csi-provider-openbao",
			value: `{"apiVersion":"helm.toolkit.fluxcd.io/v2","kind":"HelmRelease","spec":{"values":{"openbao":{"csi":{"image":{"registry":"default-registry.local/mirror/quay.io","repository":"openbao/openbao-csi-provider"}}},"lvm":{"image":{"registry":"default-registry.local/mirror/registry.k8s.io/"}},"flux2":{"cli":{"image":"default-registry.local/mirror/ghcr.io/fluxcd/flux-cli"}},"app":{"image":{"repository":"default-registry.local/mirror/ghcr.io/podplane/operator"}}}}}`,
			want:  `{"apiVersion":"helm.toolkit.fluxcd.io/v2","kind":"HelmRelease","spec":{"values":{"openbao":{"csi":{"image":{"registry":"quay.io","repository":"openbao/openbao-csi-provider"}}},"lvm":{"image":{"registry":"registry.k8s.io/"}},"flux2":{"cli":{"image":"ghcr.io/fluxcd/flux-cli"}},"app":{"image":{"repository":"ghcr.io/podplane/operator"}}}}}`,
		},
		{
			name:  "mirrored Envoy Gateway config",
			key:   "/registry/configmaps/platform-envoy-gateway/envoy-gateway-config",
			value: `{"apiVersion":"v1","kind":"ConfigMap","data":{"envoy-gateway.yaml":"envoyProxy:\n  provider:\n    kubernetes:\n      envoyDeployment:\n        container:\n          image: default-registry.local/mirror/docker.io/envoyproxy/envoy:distroless-v1.39.1\nprovider:\n  kubernetes:\n    rateLimitDeployment:\n      container:\n        image: docker.io/envoyproxy/ratelimit:0482748e\n    shutdownManager:\n      image: default-registry.local/mirror/docker.io/envoyproxy/gateway:v1.9.2\n  # image: default-registry.local/mirror/docker.io/kept\n"}}`,
			want:  `{"apiVersion":"v1","kind":"ConfigMap","data":{"envoy-gateway.yaml":"envoyProxy:\n  provider:\n    kubernetes:\n      envoyDeployment:\n        container:\n          image: docker.io/envoyproxy/envoy:distroless-v1.39.1\nprovider:\n  kubernetes:\n    rateLimitDeployment:\n      container:\n        image: docker.io/envoyproxy/ratelimit:0482748e\n    shutdownManager:\n      image: docker.io/envoyproxy/gateway:v1.9.2\n  # image: default-registry.local/mirror/docker.io/kept\n"}}`,
		},
		{
			name:  "mirrored Deployment",
			key:   "/registry/deployments/platform-fluxcd/helm-controller",
			value: `{"apiVersion":"apps/v1","kind":"Deployment","spec":{"template":{"spec":{"containers":[{"name":"manager","image":"default-registry.local/mirror/ghcr.io/fluxcd/helm-controller:v1.5.3","args":["--extProcImage=default-registry.local/mirror/docker.io/envoyproxy/ai-gateway-extproc:v1.2.0","--logLevel=info"]}]}}}}`,
			want:  `{"apiVersion":"apps/v1","kind":"Deployment","spec":{"template":{"spec":{"containers":[{"name":"manager","image":"ghcr.io/fluxcd/helm-controller:v1.5.3","args":["--extProcImage=docker.io/envoyproxy/ai-gateway-extproc:v1.2.0","--logLevel=info"]}]}}}}`,
		},
		{
			name:  "coredns HelmRelease",
			key:   "/registry/helm.toolkit.fluxcd.io/helmreleases/platform-coredns/coredns",
			value: `{"apiVersion":"helm.toolkit.fluxcd.io/v2","kind":"HelmRelease","spec":{"values":{"platform":{"coredns":{"staticRecords":{"host.podplane.internal":["10.0.2.2"]}}},"coredns":{"replicaCount":2}}}}`,
			want:  `{"apiVersion":"helm.toolkit.fluxcd.io/v2","kind":"HelmRelease","spec":{"values":{"coredns":{"replicaCount":2}}}}`,
		},
		{
			name:  "coredns static records",
			key:   "/registry/configmaps/platform-coredns/platform-coredns-static-records",
			value: `{"apiVersion":"v1","kind":"ConfigMap","data":{"hosts":"10.0.2.2 host.podplane.internal\n"}}`,
			want:  `{"apiVersion":"v1","kind":"ConfigMap","data":{"hosts":""}}`,
		},
		{
			name:  "envoy-gateway HelmRelease",
			key:   "/registry/helm.toolkit.fluxcd.io/helmreleases/platform-envoy-gateway/envoy-gateway",
			value: `{"apiVersion":"helm.toolkit.fluxcd.io/v2","kind":"HelmRelease","spec":{"values":{"platform":{"envoyGateway":{"ingress":{"enabled":true,"domains":[{"apex":"default.localhost"}]}}}}}}`,
			want:  `{"apiVersion":"helm.toolkit.fluxcd.io/v2","kind":"HelmRelease","spec":{"values":{"platform":{"envoyGateway":{"ingress":{"enabled":true}}}}}}`,
		},
		{
			name:  "Gateway ingress listeners",
			key:   "/registry/gateway.networking.k8s.io/gateways/platform-envoy-gateway/platform-envoy-gateway",
			value: `{"apiVersion":"gateway.networking.k8s.io/v1","kind":"Gateway","spec":{"gatewayClassName":"platform-envoy-gateway","listeners":[{"name":"http","protocol":"HTTP","port":80},{"name":"https-default-localhost","protocol":"HTTPS","hostname":"default.localhost"},{"name":"https-wildcard-default-localhost","protocol":"HTTPS","hostname":"*.default.localhost"}]}}`,
			want:  `{"apiVersion":"gateway.networking.k8s.io/v1","kind":"Gateway","spec":{"gatewayClassName":"platform-envoy-gateway","listeners":[{"name":"http","protocol":"HTTP","port":80}]}}`,
		},
		{
			name:  "EnvoyProxy ingress certificates",
			key:   "/registry/gateway.envoyproxy.io/envoyproxies/platform-envoy-gateway/platform-envoy-gateway",
			value: `{"apiVersion":"gateway.envoyproxy.io/v1alpha1","kind":"EnvoyProxy","spec":{"provider":{"kubernetes":{"envoyDaemonSet":{"patch":{"value":{"spec":{"template":{"spec":{"containers":[{"name":"envoy"},{"name":"podplane-sds","args":["sds","--socket=/var/run/podplane-sds/sds.sock","--node-certificate=default.localhost","--domain-certificate=bundle-a=a.example"]}]}}}}}}}}}}`,
			want:  `{"apiVersion":"gateway.envoyproxy.io/v1alpha1","kind":"EnvoyProxy","spec":{"provider":{"kubernetes":{"envoyDaemonSet":{"patch":{"value":{"spec":{"template":{"spec":{"containers":[{"name":"envoy"},{"name":"podplane-sds","args":["sds","--socket=/var/run/podplane-sds/sds.sock"]}]}}}}}}}}}}`,
		},
		{
			name:  "zot HelmRelease",
			key:   "/registry/helm.toolkit.fluxcd.io/helmreleases/platform-zot-registry/zot-registry",
			value: `{"apiVersion":"helm.toolkit.fluxcd.io/v2","kind":"HelmRelease","spec":{"values":{"platform":{"zotRegistry":{"oidc":{"issuer":"https://oidc.localhost:52440/oidc","audience":"default","certificateAuthority":"cert"},"registryHostname":"default-registry.local","logLevel":"debug","storage":{"endpoint":"http://10.0.2.2:52439/s3/cache","secretAccessKey":"test"}}}}}}`,
			want:  `{"apiVersion":"helm.toolkit.fluxcd.io/v2","kind":"HelmRelease","spec":{"values":{"platform":{"zotRegistry":{"logLevel":"debug"}}}}}`,
		},
		{
			name:  "zot config",
			key:   "/registry/configmaps/platform-zot-registry/zot-registry-config",
			value: `{"apiVersion":"v1","kind":"ConfigMap","data":{"config.json":"{\n  \"http\": {\n    \"auth\": {\n      \"bearer\": {\n        \"oidc\": [{\"issuer\": \"https://oidc.localhost:52440/oidc\", \"audiences\": [\"default\"]}],\n        \"realm\": \"https://default-registry.local/zot/auth/token\",\n        \"service\": \"default-registry.local\"\n      }\n    },\n    \"port\": \"5000\"\n  },\n  \"storage\": {\"rootDirectory\": \"/var/lib/registry\", \"storageDriver\": {\"regionendpoint\": \"http://10.0.2.2:52439/s3/cache\"}}\n}"}}`,
			want:  `{"apiVersion":"v1","kind":"ConfigMap","data":{"config.json":"{\"http\":{\"port\":\"5000\"},\"storage\":{\"rootDirectory\":\"/var/lib/registry\"}}"}}`,
		},
		{
			name:  "agent-router HelmRelease",
			key:   "/registry/helm.toolkit.fluxcd.io/helmreleases/platform-agent-router/agent-router",
			value: `{"apiVersion":"helm.toolkit.fluxcd.io/v2","kind":"HelmRelease","spec":{"values":{"platform":{"agentRouter":{"spiffeTrustDomain":"default.k8s.localhost"}},"ai-gateway-helm":{"controller":{"image":{"repository":"controller"}}}}}}`,
			want:  `{"apiVersion":"helm.toolkit.fluxcd.io/v2","kind":"HelmRelease","spec":{"values":{"ai-gateway-helm":{"controller":{"image":{"repository":"controller"}}}}}}`,
		},
		{
			name:  "openbao HelmRelease",
			key:   "/registry/helm.toolkit.fluxcd.io/helmreleases/platform-secrets-store-csi-provider-openbao/secrets-store-csi-provider-openbao",
			value: `{"apiVersion":"helm.toolkit.fluxcd.io/v2","kind":"HelmRelease","spec":{"interval":"10m","values":{"openbao":{` + caVolumes + `},"podplane":{"secrets":{"providers":{"local-fakevault":{"caCert":"cert"}}}}}}}`,
			want:  `{"apiVersion":"helm.toolkit.fluxcd.io/v2","kind":"HelmRelease","spec":{"interval":"10m","values":{"openbao":{"csi":{"volumes":[{"name":"extra"}]}}}}}`,
		},
		{
			name:  "operator HelmRelease",
			key:   "/registry/helm.toolkit.fluxcd.io/helmreleases/platform-podplane-operator/podplane-operator",
			value: `{"apiVersion":"helm.toolkit.fluxcd.io/v2","kind":"HelmRelease","spec":{"values":{"podplane":{"operator":{"config":{"cluster":{"id":"default","oidc":{"issuerURL":"https://oidc.localhost:52440/oidc"},"spiffe":{"trustDomain":"default.k8s.localhost"}},"workloadCertificates":{"caPath":"/ca"},"secrets":{"defaultProvider":"local-fakevault","keyRotation":"6h","providers":{"local-fakevault":{"caCert":"cert"}}}}}}}}}`,
			want:  `{"apiVersion":"helm.toolkit.fluxcd.io/v2","kind":"HelmRelease","spec":{"values":{"podplane":{"operator":{"config":{"workloadCertificates":{"caPath":"/ca"},"secrets":{"keyRotation":"6h"}}}}}}}`,
		},
		{
			name:  "operator config",
			key:   "/registry/configmaps/platform-podplane-operator/platform-podplane-operator-config",
			value: `{"apiVersion":"v1","kind":"ConfigMap","data":{"config.json":"{\"cluster\":{\"id\":\"default\",\"oidc\":{\"issuer_url\":\"https://oidc.localhost:52440/oidc\"},\"spiffe\":{\"trust_domain\":\"default.k8s.localhost\"}},\"rbac\":{\"namespace_group_bindings\":true},\"secrets\":{\"default_provider\":\"local-fakevault\",\"key_rotation\":\"6h\",\"providers\":{\"local-fakevault\":{\"ca_cert\":\"cert\"}}}}"}}`,
			want:  `{"apiVersion":"v1","kind":"ConfigMap","data":{"config.json":"{\"rbac\":{\"namespace_group_bindings\":true},\"secrets\":{\"key_rotation\":\"6h\"}}"}}`,
		},
		{
			name:  "CSI provider DaemonSet",
			key:   "/registry/daemonsets/platform-secrets-store-csi-provider-openbao/platform-secrets-store-csi-provider-openbao-csi-provider",
			value: `{"apiVersion":"apps/v1","kind":"DaemonSet","spec":{"template":{"spec":{"containers":[{"name":"provider","image":"quay.io/openbao/openbao-csi-provider:2.0.2","volumeMounts":[{"name":"providervol"},{"name":"provider-ca-local-fakevault"}]},{"name":"agent","image":"quay.io/openbao/openbao:2.5.5","volumeMounts":[{"name":"provider-ca-local-fakevault"}]}],"volumes":[{"name":"providervol"},{"name":"provider-ca-local-fakevault"}]}}}}`,
			want:  `{"apiVersion":"apps/v1","kind":"DaemonSet","spec":{"template":{"spec":{"containers":[{"image":"quay.io/openbao/openbao-csi-provider:2.0.2","name":"provider","volumeMounts":[{"name":"providervol"}]},{"image":"quay.io/openbao/openbao:2.5.5","name":"agent"}],"volumes":[{"name":"providervol"}]}}}}`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, err := Transforms.TransformValue([]byte(tt.key), []byte(tt.value))
			if err != nil {
				t.Fatal(err)
			}
			if !jsonEqual(t, got, []byte(tt.want)) {
				t.Fatalf("TransformValue =\n%s\nwant\n%s", got, tt.want)
			}
		})
	}
}

// TestTransformsResetCapturedClusterStateObjects checks the same reset for
// built-in records stored as Kubernetes protobuf.
func TestTransformsResetCapturedClusterStateObjects(t *testing.T) {
	t.Parallel()

	daemonSet := &appsv1.DaemonSet{
		TypeMeta: metav1.TypeMeta{APIVersion: "apps/v1", Kind: "DaemonSet"},
		Spec: appsv1.DaemonSetSpec{Template: corev1.PodTemplateSpec{Spec: corev1.PodSpec{
			Containers: []corev1.Container{{Name: "provider", Image: "quay.io/openbao/openbao-csi-provider:2.0.2", VolumeMounts: []corev1.VolumeMount{{Name: "providervol"}, {Name: "provider-ca-local-fakevault"}}}},
			Volumes:    []corev1.Volume{{Name: "provider-ca-local-fakevault"}, {Name: "providervol"}},
		}}},
	}
	if !Transforms.TransformObject("/registry/daemonsets/platform-secrets-store-csi-provider-openbao/platform-secrets-store-csi-provider-openbao-csi-provider", daemonSet) {
		t.Fatal("TransformObject reported no DaemonSet change")
	}
	deployment := &appsv1.Deployment{
		TypeMeta: metav1.TypeMeta{APIVersion: "apps/v1", Kind: "Deployment"},
		Spec: appsv1.DeploymentSpec{Template: corev1.PodTemplateSpec{Spec: corev1.PodSpec{
			InitContainers: []corev1.Container{{Name: "init", Image: "default-registry.local/mirror/docker.io/library/busybox:1"}},
			Containers:     []corev1.Container{{Name: "manager", Image: "default-registry.local/mirror/ghcr.io/fluxcd/helm-controller:v1.5.3", Args: []string{"--extProcImage=default-registry.local/mirror/docker.io/envoyproxy/ai-gateway-extproc:v1.2.0"}}},
		}}},
	}
	if !Transforms.TransformObject("/registry/deployments/platform-fluxcd/helm-controller", deployment) {
		t.Fatal("TransformObject reported no Deployment change")
	}
	deploymentPod := deployment.Spec.Template.Spec
	if got := []string{deploymentPod.InitContainers[0].Image, deploymentPod.Containers[0].Image, deploymentPod.Containers[0].Args[0]}; !slices.Equal(got, []string{"docker.io/library/busybox:1", "ghcr.io/fluxcd/helm-controller:v1.5.3", "--extProcImage=docker.io/envoyproxy/ai-gateway-extproc:v1.2.0"}) {
		t.Fatalf("Deployment images = %v", got)
	}

	podSpec := daemonSet.Spec.Template.Spec
	if len(podSpec.Volumes) != 1 || podSpec.Volumes[0].Name != "providervol" || len(podSpec.Containers[0].VolumeMounts) != 1 || podSpec.Containers[0].VolumeMounts[0].Name != "providervol" {
		t.Fatalf("DaemonSet pod spec = %+v", podSpec)
	}

	configMap := &corev1.ConfigMap{
		TypeMeta: metav1.TypeMeta{APIVersion: "v1", Kind: "ConfigMap"},
		Data:     map[string]string{"config.json": `{"cluster":{"id":"default"},"secrets":{"default_provider":"local-fakevault","key_rotation":"6h","providers":{"local-fakevault":{}}}}`},
	}
	if !Transforms.TransformObject("/registry/configmaps/platform-podplane-operator/platform-podplane-operator-config", configMap) {
		t.Fatal("TransformObject reported no ConfigMap change")
	}
	if !jsonEqual(t, []byte(configMap.Data["config.json"]), []byte(`{"secrets":{"key_rotation":"6h"}}`)) {
		t.Fatalf("operator config = %s", configMap.Data["config.json"])
	}

	zotConfig := &corev1.ConfigMap{
		TypeMeta: metav1.TypeMeta{APIVersion: "v1", Kind: "ConfigMap"},
		Data:     map[string]string{"config.json": `{"http":{"auth":{"bearer":{"oidc":[{"issuer":"https://oidc.localhost:52440/oidc"}],"service":"default-registry.local"}},"port":"5000"}}`},
	}
	if !Transforms.TransformObject("/registry/configmaps/platform-zot-registry/zot-registry-config", zotConfig) {
		t.Fatal("TransformObject reported no zot ConfigMap change")
	}
	if !jsonEqual(t, []byte(zotConfig.Data["config.json"]), []byte(`{"http":{"port":"5000"}}`)) {
		t.Fatalf("zot config = %s", zotConfig.Data["config.json"])
	}
}

// jsonEqual reports whether got and want encode the same JSON value, and
// fails the test when either is not JSON.
func jsonEqual(t *testing.T, got, want []byte) bool {
	t.Helper()
	var gotValue, wantValue any
	if err := json.Unmarshal(got, &gotValue); err != nil {
		t.Fatalf("decode %s: %v", got, err)
	}
	if err := json.Unmarshal(want, &wantValue); err != nil {
		t.Fatalf("decode %s: %v", want, err)
	}
	gotJSON, _ := json.Marshal(gotValue)
	wantJSON, _ := json.Marshal(wantValue)
	return string(gotJSON) == string(wantJSON)
}

func TestMinimalTransformsResetPlatformState(t *testing.T) {
	t.Parallel()

	helmRelease := []byte(`{"apiVersion":"helm.toolkit.fluxcd.io/v2","kind":"HelmRelease","metadata":{"name":"platform-components"},"spec":{"values":{"platform":{"components":{"apps":{"traefik":{"enabled":true}}}}}}}`)
	got, err := MinimalTransforms.TransformValue([]byte("/registry/helm.toolkit.fluxcd.io/helmreleases/platform-components/platform-components"), helmRelease)
	if err != nil {
		t.Fatalf("TransformValue(platform-components): %v", err)
	}
	var obj map[string]any
	if err := json.Unmarshal(got, &obj); err != nil {
		t.Fatalf("decode transformed HelmRelease: %v", err)
	}
	if _, ok := obj["spec"].(map[string]any)["values"]; ok {
		t.Fatalf("minimal platform-components values were not removed: %s", got)
	}

	rangeAllocation := []byte(`{"apiVersion":"v1","kind":"RangeAllocation","data":"IAAAAAAAAAAAAAg=","range":"30000-32767"}`)
	got, err = MinimalTransforms.TransformValue([]byte("/registry/ranges/servicenodeports"), rangeAllocation)
	if err != nil {
		t.Fatalf("TransformValue(servicenodeports): %v", err)
	}
	if err := json.Unmarshal(got, &obj); err != nil {
		t.Fatalf("decode transformed RangeAllocation: %v", err)
	}
	if obj["data"] != "" {
		t.Fatalf("servicenodeports data = %v, want empty", obj["data"])
	}

	clusterRole := []byte(`{"apiVersion":"rbac.authorization.k8s.io/v1","kind":"ClusterRole","rules":[{"apiGroups":["cert-manager.io"],"resources":["certificates"],"verbs":["get"]},{"apiGroups":["secrets-api.podplane.dev"],"resources":["publickeys"],"verbs":["get"]},{"apiGroups":["secrets-api.podplane.dev"],"resources":["secretproviderkeyspaces"],"verbs":["get"]},{"apiGroups":["secrets.podplane.dev"],"resources":["secretproviderbindings"],"verbs":["get"]},{"apiGroups":["secrets-store.csi.x-k8s.io"],"resources":["secretproviderclasses"],"verbs":["get"]},{"apiGroups":["source.toolkit.fluxcd.io"],"resources":["gitrepositories"],"verbs":["get"]}]}`)
	got, err = MinimalTransforms.TransformValue([]byte("/registry/clusterroles/view"), clusterRole)
	if err != nil {
		t.Fatalf("TransformValue(view ClusterRole): %v", err)
	}
	if err := json.Unmarshal(got, &obj); err != nil {
		t.Fatalf("decode transformed ClusterRole: %v", err)
	}
	rules := obj["rules"].([]any)
	if len(rules) != 1 {
		t.Fatalf("rules length = %d, want 1: %s", len(rules), got)
	}
	apiGroups := rules[0].(map[string]any)["apiGroups"].([]any)
	if apiGroups[0] != "source.toolkit.fluxcd.io" {
		t.Fatalf("remaining apiGroups = %#v, want Flux rule", apiGroups)
	}

	role := &rbacv1.ClusterRole{Rules: []rbacv1.PolicyRule{
		{APIGroups: []string{"secrets-api.podplane.dev"}, Resources: []string{"publickeys"}, Verbs: []string{"get"}},
		{APIGroups: []string{"secrets-store.csi.x-k8s.io"}, Resources: []string{"secretproviderclasses"}, Verbs: []string{"get"}},
		{APIGroups: []string{"source.toolkit.fluxcd.io"}, Resources: []string{"gitrepositories"}, Verbs: []string{"get"}},
	}}
	if !removeAddonAggregatedRBACRulesObject(role) {
		t.Fatal("protobuf ClusterRole transform did not report a change")
	}
	if len(role.Rules) != 1 || role.Rules[0].APIGroups[0] != "source.toolkit.fluxcd.io" {
		t.Fatalf("protobuf ClusterRole rules = %#v, want only Flux rule", role.Rules)
	}
}

func TestTransformsNormalizeWorkloadImages(t *testing.T) {
	t.Parallel()
	value := []byte(`{"apiVersion":"apps/v1","kind":"Deployment","spec":{"template":{"spec":{"initContainers":[{"name":"init","image":"coredns/coredns:v1.12.1"}],"containers":[{"name":"app","image":"caddy:2"}],"ephemeralContainers":[{"name":"debug","image":"localhost/debug:latest"}]}}}}`)
	got, err := Transforms.TransformValue([]byte("/registry/deployments/platform-example/example"), value)
	if err != nil {
		t.Fatalf("TransformValue: %v", err)
	}
	var deployment map[string]any
	if err := json.Unmarshal(got, &deployment); err != nil {
		t.Fatalf("decode transformed deployment: %v", err)
	}
	podSpec := deployment["spec"].(map[string]any)["template"].(map[string]any)["spec"].(map[string]any)
	if image := containerImage(t, podSpec, "initContainers", 0); image != "docker.io/coredns/coredns:v1.12.1" {
		t.Fatalf("init image = %q, want normalized Docker Hub repo", image)
	}
	if image := containerImage(t, podSpec, "containers", 0); image != "docker.io/library/caddy:2" {
		t.Fatalf("container image = %q, want normalized Docker Hub library repo", image)
	}
	if image := containerImage(t, podSpec, "ephemeralContainers", 0); image != "localhost/debug:latest" {
		t.Fatalf("ephemeral image = %q, want unchanged explicit localhost registry", image)
	}

	statefulSet := &appsv1.StatefulSet{
		TypeMeta: metav1.TypeMeta{APIVersion: "apps/v1", Kind: "StatefulSet"},
		Spec: appsv1.StatefulSetSpec{Template: corev1.PodTemplateSpec{Spec: corev1.PodSpec{
			Containers: []corev1.Container{{Name: "registry", Image: "registry:3"}},
		}}},
	}
	if !Transforms.TransformObject("/registry/statefulsets/platform-registry/platform-registry", statefulSet) {
		t.Fatalf("TransformObject reported no StatefulSet change")
	}
	if image := statefulSet.Spec.Template.Spec.Containers[0].Image; image != "docker.io/library/registry:3" {
		t.Fatalf("StatefulSet image = %q, want normalized Docker Hub library repo", image)
	}
}

func TestAgenticTransformsScaleEnvoyGatewayDeploymentToZero(t *testing.T) {
	t.Parallel()
	value := []byte(`{"apiVersion":"apps/v1","kind":"Deployment","spec":{"replicas":1}}`)
	got, err := Pipeline().Transforms("agentic").TransformValue([]byte(envoyGatewayDeploymentKey), value)
	if err != nil {
		t.Fatalf("TransformValue: %v", err)
	}
	var deployment map[string]any
	if err := json.Unmarshal(got, &deployment); err != nil {
		t.Fatalf("decode transformed deployment: %v", err)
	}
	if replicas := deployment["spec"].(map[string]any)["replicas"]; replicas != float64(0) {
		t.Fatalf("replicas = %v, want 0", replicas)
	}

	unchanged, err := Pipeline().Transforms("none").TransformValue([]byte(envoyGatewayDeploymentKey), value)
	if err != nil {
		t.Fatalf("TransformValue(none): %v", err)
	}
	if string(unchanged) != string(value) {
		t.Fatalf("non-profile transform changed replicas: got %s, want %s", unchanged, value)
	}

	replicas := int32(1)
	typed := &appsv1.Deployment{
		TypeMeta: metav1.TypeMeta{APIVersion: "apps/v1", Kind: "Deployment"},
		Spec:     appsv1.DeploymentSpec{Replicas: &replicas},
	}
	if !Pipeline().Transforms("agentic").TransformObject(envoyGatewayDeploymentKey, typed) {
		t.Fatal("agentic protobuf transform did not report a change")
	}
	if typed.Spec.Replicas == nil || *typed.Spec.Replicas != 0 {
		t.Fatalf("protobuf Deployment replicas = %v, want 0", typed.Spec.Replicas)
	}
}

func TestNormalizeServiceClusterIPs(t *testing.T) {
	nextGeneratedServiceIP.Store(firstGeneratedServiceIP)
	cases := []struct {
		key        string
		namespace  string
		name       string
		clusterIP  string
		wantIP     string
		wantIPList []string
	}{
		{"/registry/services/specs/platform-alpha/alpha", "platform-alpha", "alpha", "198.18.5.149", "198.18.0.2", []string{"198.18.0.2"}},
		{"/registry/services/specs/platform-zeta/zeta", "platform-zeta", "zeta", "198.19.202.64", "198.18.0.3", []string{"198.18.0.3"}},
		{"/registry/services/specs/default/kubernetes", "default", "kubernetes", "198.18.0.1", "198.18.0.1", []string{"198.18.0.1", "fdc6::1"}},
		{"/registry/services/specs/platform-headless/headless", "platform-headless", "headless", "None", "None", []string{"None"}},
		{"/registry/services/specs/platform-coredns/platform-coredns", "platform-coredns", "platform-coredns", "198.19.255.254", "198.19.255.254", []string{"198.19.255.254", "fdc6::ffff"}},
	}
	for _, tc := range cases {
		got, err := Transforms.TransformValue([]byte(tc.key), serviceValueFixture(tc.namespace, tc.name, tc.clusterIP))
		if err != nil {
			t.Fatalf("TransformValue(%s): %v", tc.key, err)
		}
		assertServiceClusterIP(t, got, tc.wantIP, tc.wantIPList)
	}
}

// containerImage returns one image field from a decoded JSON pod spec fixture.
func containerImage(t *testing.T, podSpec map[string]any, field string, index int) string {
	t.Helper()
	items := podSpec[field].([]any)
	container := items[index].(map[string]any)
	return container["image"].(string)
}

func serviceValueFixture(namespace, name, clusterIP string) []byte {
	return []byte(`{"apiVersion":"v1","kind":"Service","metadata":{"namespace":"` + namespace + `","name":"` + name + `"},"spec":{"clusterIP":"` + clusterIP + `","clusterIPs":["` + clusterIP + `"],"ipFamilies":["IPv4","IPv6"],"ipFamilyPolicy":"PreferDualStack"}}`)
}

func assertServiceClusterIP(t *testing.T, value []byte, wantIP string, wantIPList []string) {
	t.Helper()
	var service map[string]any
	if err := json.Unmarshal(value, &service); err != nil {
		t.Fatalf("decode service: %v", err)
	}
	spec := service["spec"].(map[string]any)
	if got := spec["clusterIP"]; got != wantIP {
		t.Fatalf("clusterIP = %v, want %s", got, wantIP)
	}
	clusterIPs := spec["clusterIPs"].([]any)
	if len(clusterIPs) != len(wantIPList) {
		t.Fatalf("clusterIPs = %#v, want %#v", clusterIPs, wantIPList)
	}
	for i, want := range wantIPList {
		if clusterIPs[i] != want {
			t.Fatalf("clusterIPs = %#v, want %#v", clusterIPs, wantIPList)
		}
	}
}
