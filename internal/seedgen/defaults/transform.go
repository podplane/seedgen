// Podplane <https://podplane.dev>
// Copyright The Podplane Authors
// SPDX-License-Identifier: Apache-2.0

package defaults

import (
	"encoding/json"
	"fmt"
	"net/netip"
	"slices"
	"strings"
	"sync/atomic"

	"github.com/podplane/seedgen/pkg/pipeline"
	admissionv1 "k8s.io/api/admissionregistration/v1"
	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/runtime"
)

const (
	firstGeneratedServiceIP = 2
	lastGeneratedServiceIP  = 254
)

var nextGeneratedServiceIP atomic.Uint64

func init() {
	nextGeneratedServiceIP.Store(firstGeneratedServiceIP)
}

// Transforms is the built-in Podplane seed transform table.
var Transforms = pipeline.Transforms{
	pipeline.KeyTransform{Key: "/registry/mutatingwebhookconfigurations/envoy-ai-gateway-gateway-pod-mutator.platform-agent-router", JSONTransforms: []pipeline.JSONTransform{clearAgentRouterCABundle}, ProtobufTransforms: []pipeline.ProtobufTransform{clearAgentRouterCABundleObject}},
	pipeline.KeyTransform{Key: "/registry/helm.toolkit.fluxcd.io/helmreleases/platform-agent-router/agent-router", JSONTransforms: []pipeline.JSONTransform{scrubAgentRouterValues}},
	pipeline.KeyTransform{Key: "/registry/helm.toolkit.fluxcd.io/helmreleases/platform-sourcegateway/sourcegateway", JSONTransforms: []pipeline.JSONTransform{scrubSourceGatewayValues}},
	pipeline.KeyTransform{Key: "/registry/secrets.podplane.dev/secretproviderbindings/platform-sourcegateway/sourcegateway", JSONTransforms: []pipeline.JSONTransform{scrubSourceGatewayBinding}},
	pipeline.PrefixTransform{Prefix: "/registry/cert-manager.io/certificates/", APIPrefix: "cert-manager.io/", Kind: "Certificate", JSONTransforms: []pipeline.JSONTransform{resetReadyCondition}},
	pipeline.PrefixTransform{Prefix: "/registry/cert-manager.io/issuers/", APIPrefix: "cert-manager.io/", Kind: "Issuer", JSONTransforms: []pipeline.JSONTransform{resetReadyCondition}},
	pipeline.PrefixTransform{Prefix: "/registry/cert-manager.io/clusterissuers/", APIPrefix: "cert-manager.io/", Kind: "ClusterIssuer", JSONTransforms: []pipeline.JSONTransform{resetReadyCondition}},
	pipeline.PrefixTransform{Prefix: "/registry/helm.toolkit.fluxcd.io/helmreleases/", APIPrefix: "helm.toolkit.fluxcd.io/", Kind: "HelmRelease", JSONTransforms: []pipeline.JSONTransform{resetReadyCondition}},
	pipeline.PrefixTransform{Prefix: "/registry/policy.cert-manager.io/certificaterequestpolicies/", APIPrefix: "policy.cert-manager.io/", Kind: "CertificateRequestPolicy", JSONTransforms: []pipeline.JSONTransform{resetReadyCondition}},
	pipeline.PrefixTransform{Prefix: "/registry/", JSONTransforms: []pipeline.JSONTransform{unmirrorImageFields}},
	pipeline.PrefixTransform{Prefix: "/registry/deployments/", APIVersion: "apps/v1", Kind: "Deployment", JSONTransforms: []pipeline.JSONTransform{resetAvailableCondition, normalizePodTemplateSpecImages}, ProtobufTransforms: []pipeline.ProtobufTransform{resetDeploymentAvailableCondition, normalizeTypedPodTemplateSpecImages}},
	pipeline.PrefixTransform{Prefix: "/registry/daemonsets/", APIVersion: "apps/v1", Kind: "DaemonSet", JSONTransforms: []pipeline.JSONTransform{resetDaemonSetAvailability, normalizePodTemplateSpecImages}, ProtobufTransforms: []pipeline.ProtobufTransform{resetTypedDaemonSetAvailability, normalizeTypedPodTemplateSpecImages}},
	pipeline.PrefixTransform{Prefix: "/registry/statefulsets/", APIVersion: "apps/v1", Kind: "StatefulSet", JSONTransforms: []pipeline.JSONTransform{normalizePodTemplateSpecImages}, ProtobufTransforms: []pipeline.ProtobufTransform{normalizeTypedPodTemplateSpecImages}},
	pipeline.PrefixTransform{Prefix: "/registry/services/specs/", APIVersion: "v1", Kind: "Service", JSONTransforms: []pipeline.JSONTransform{preferDualStackService, normalizeGeneratedServiceClusterIP}, ProtobufTransforms: []pipeline.ProtobufTransform{preferDualStackServiceObject, normalizeGeneratedServiceClusterIPObject}},
	pipeline.KeyTransform{Key: "/registry/helm.toolkit.fluxcd.io/helmreleases/platform-components/platform-components", JSONTransforms: []pipeline.JSONTransform{scrubPlatformComponentsValues}},
	pipeline.KeyTransform{Key: "/registry/helm.toolkit.fluxcd.io/helmreleases/platform-podplane-operator/podplane-operator", JSONTransforms: []pipeline.JSONTransform{scrubOperatorValues}},
	pipeline.KeyTransform{Key: "/registry/configmaps/platform-podplane-operator/platform-podplane-operator-config", JSONTransforms: []pipeline.JSONTransform{resetConfigFile(resetOperatorConfig)}, ProtobufTransforms: []pipeline.ProtobufTransform{resetConfigFileObject(resetOperatorConfig)}},
	pipeline.KeyTransform{Key: "/registry/configmaps/platform-envoy-gateway/envoy-gateway-config", JSONTransforms: []pipeline.JSONTransform{rewriteDataFile("envoy-gateway.yaml", unmirrorYAMLImages)}, ProtobufTransforms: []pipeline.ProtobufTransform{rewriteDataFileObject("envoy-gateway.yaml", unmirrorYAMLImages)}},
	pipeline.KeyTransform{Key: "/registry/configmaps/platform-agent-router/envoy-gateway-config", JSONTransforms: []pipeline.JSONTransform{rewriteDataFile("envoy-gateway.yaml", unmirrorYAMLImages)}, ProtobufTransforms: []pipeline.ProtobufTransform{rewriteDataFileObject("envoy-gateway.yaml", unmirrorYAMLImages)}},
	pipeline.KeyTransform{Key: "/registry/helm.toolkit.fluxcd.io/helmreleases/platform-coredns/coredns", JSONTransforms: []pipeline.JSONTransform{scrubCoreDNSValues}},
	pipeline.KeyTransform{Key: "/registry/configmaps/platform-coredns/platform-coredns-static-records", JSONTransforms: []pipeline.JSONTransform{rewriteDataFile("hosts", emptyFile)}, ProtobufTransforms: []pipeline.ProtobufTransform{rewriteDataFileObject("hosts", emptyFile)}},
	pipeline.KeyTransform{Key: "/registry/helm.toolkit.fluxcd.io/helmreleases/platform-envoy-gateway/envoy-gateway", JSONTransforms: []pipeline.JSONTransform{scrubEnvoyGatewayValues}},
	pipeline.KeyTransform{Key: "/registry/gateway.networking.k8s.io/gateways/platform-envoy-gateway/platform-envoy-gateway", JSONTransforms: []pipeline.JSONTransform{removeIngressListeners}},
	pipeline.KeyTransform{Key: "/registry/gateway.envoyproxy.io/envoyproxies/platform-envoy-gateway/platform-envoy-gateway", JSONTransforms: []pipeline.JSONTransform{removeIngressCertificateArgs}},
	pipeline.KeyTransform{Key: "/registry/helm.toolkit.fluxcd.io/helmreleases/platform-zot-registry/zot-registry", JSONTransforms: []pipeline.JSONTransform{scrubZotValues}},
	pipeline.KeyTransform{Key: "/registry/configmaps/platform-zot-registry/zot-registry-config", JSONTransforms: []pipeline.JSONTransform{resetConfigFile(resetZotConfig)}, ProtobufTransforms: []pipeline.ProtobufTransform{resetConfigFileObject(resetZotConfig)}},
	pipeline.KeyTransform{Key: "/registry/helm.toolkit.fluxcd.io/helmreleases/platform-secrets-store-csi-provider-openbao/secrets-store-csi-provider-openbao", JSONTransforms: []pipeline.JSONTransform{scrubProviderCAValues("openbao")}},
	pipeline.KeyTransform{Key: "/registry/helm.toolkit.fluxcd.io/helmreleases/platform-secrets-store-csi-provider-vault/secrets-store-csi-provider-vault", JSONTransforms: []pipeline.JSONTransform{scrubProviderCAValues("vault")}},
	pipeline.PrefixTransform{Prefix: "/registry/daemonsets/platform-secrets-store-csi-provider-", APIVersion: "apps/v1", Kind: "DaemonSet", JSONTransforms: []pipeline.JSONTransform{removeProviderCAVolumes}, ProtobufTransforms: []pipeline.ProtobufTransform{removeProviderCAVolumesObject}},
	pipeline.KeyTransform{Key: "/registry/source.toolkit.fluxcd.io/gitrepositories/platform-components/podplane-components", JSONTransforms: []pipeline.JSONTransform{removeComponentsGitSecretRef}},
	pipeline.KeyTransform{Key: "/registry/services/specs/default/kubernetes", JSONTransforms: []pipeline.JSONTransform{setServiceDualStack("198.18.0.1", "fdc6::1")}, ProtobufTransforms: []pipeline.ProtobufTransform{setServiceDualStackObject("198.18.0.1", "fdc6::1")}},
	pipeline.KeyTransform{Key: "/registry/services/specs/platform-coredns/platform-coredns", JSONTransforms: []pipeline.JSONTransform{setServiceDualStack("198.19.255.254", "fdc6::ffff")}, ProtobufTransforms: []pipeline.ProtobufTransform{setServiceDualStackObject("198.19.255.254", "fdc6::ffff")}},
}

func clearAgentRouterCABundle(obj map[string]any) bool {
	webhooks, _ := obj["webhooks"].([]any)
	changed := false
	for _, item := range webhooks {
		webhook, _ := item.(map[string]any)
		config, _ := webhook["clientConfig"].(map[string]any)
		if _, ok := config["caBundle"]; ok {
			delete(config, "caBundle")
			changed = true
		}
	}
	return changed
}

func clearAgentRouterCABundleObject(obj runtime.Object) bool {
	configuration := obj.(*admissionv1.MutatingWebhookConfiguration)
	changed := false
	for i := range configuration.Webhooks {
		if len(configuration.Webhooks[i].ClientConfig.CABundle) > 0 {
			configuration.Webhooks[i].ClientConfig.CABundle = nil
			changed = true
		}
	}
	return changed
}

// resetReadyCondition marks a True Ready condition as False in a JSON object.
func resetReadyCondition(obj map[string]any) bool {
	return setConditionStatus(obj, "Ready", "True", "False")
}

// resetAvailableCondition marks a True Available condition as False in a JSON
// object.
func resetAvailableCondition(obj map[string]any) bool {
	return setConditionStatus(obj, "Available", "True", "False")
}

// resetDeploymentAvailableCondition marks live Deployment availability as not
// yet established so a bootstrapped cluster reconciles it from its own state.
func resetDeploymentAvailableCondition(obj runtime.Object) bool {
	deployment := obj.(*appsv1.Deployment)
	var changed bool
	for i := range deployment.Status.Conditions {
		condition := &deployment.Status.Conditions[i]
		if condition.Type != appsv1.DeploymentAvailable || condition.Status != corev1.ConditionTrue {
			continue
		}
		condition.Status = corev1.ConditionFalse
		changed = true
	}
	return changed
}

// setConditionStatus changes matching status conditions in a JSON object from
// one status value to another.
func setConditionStatus(obj map[string]any, conditionType, from, to string) bool {
	status, ok := obj["status"].(map[string]any)
	if !ok {
		return false
	}
	conditions, ok := status["conditions"].([]any)
	if !ok {
		return false
	}
	var changed bool
	for _, item := range conditions {
		condition, ok := item.(map[string]any)
		if !ok || condition["type"] != conditionType || condition["status"] != from {
			continue
		}
		condition["status"] = to
		changed = true
	}
	return changed
}

// resetDaemonSetAvailability clears live DaemonSet availability counters in a
// JSON object.
func resetDaemonSetAvailability(obj map[string]any) bool {
	status, ok := obj["status"].(map[string]any)
	if !ok {
		return false
	}
	var changed bool
	for _, key := range []string{"numberReady", "numberAvailable"} {
		if status[key] == nil || status[key] == float64(0) {
			continue
		}
		status[key] = float64(0)
		changed = true
	}
	return changed
}

// resetTypedDaemonSetAvailability clears live DaemonSet availability counters
// that should be recomputed after the seed is bootstrapped.
func resetTypedDaemonSetAvailability(obj runtime.Object) bool {
	daemonSet := obj.(*appsv1.DaemonSet)
	var changed bool
	if daemonSet.Status.NumberReady != 0 {
		daemonSet.Status.NumberReady = 0
		changed = true
	}
	if daemonSet.Status.NumberAvailable != 0 {
		daemonSet.Status.NumberAvailable = 0
		changed = true
	}
	return changed
}

// normalizePodTemplateSpecImages normalizes image references under a workload's
// JSON pod template spec, in container images and arguments, to their upstream
// references.
func normalizePodTemplateSpecImages(obj map[string]any) bool {
	spec, ok := obj["spec"].(map[string]any)
	if !ok {
		return false
	}
	template, ok := spec["template"].(map[string]any)
	if !ok {
		return false
	}
	podSpec, ok := template["spec"].(map[string]any)
	if !ok {
		return false
	}
	var changed bool
	for _, key := range []string{"initContainers", "containers", "ephemeralContainers"} {
		items, ok := podSpec[key].([]any)
		if !ok {
			continue
		}
		for _, item := range items {
			container, ok := item.(map[string]any)
			if !ok {
				continue
			}
			if image, ok := container["image"].(string); ok && image != "" {
				if normalized := canonicalImageRef(image); normalized != image {
					container["image"] = normalized
					changed = true
				}
			}
			args, _ := container["args"].([]any)
			for i, item := range args {
				if arg, ok := item.(string); ok {
					if unmirrored := unmirrorArg(arg); unmirrored != arg {
						args[i] = unmirrored
						changed = true
					}
				}
			}
		}
	}
	return changed
}

// normalizeTypedPodTemplateSpecImages normalizes image references under a typed
// workload pod template spec.
func normalizeTypedPodTemplateSpecImages(obj runtime.Object) bool {
	switch workload := obj.(type) {
	case *appsv1.Deployment:
		return normalizeTypedPodSpecImages(&workload.Spec.Template.Spec)
	case *appsv1.DaemonSet:
		return normalizeTypedPodSpecImages(&workload.Spec.Template.Spec)
	case *appsv1.StatefulSet:
		return normalizeTypedPodSpecImages(&workload.Spec.Template.Spec)
	default:
		return false
	}
}

// normalizeTypedPodSpecImages normalizes image references in typed pod spec
// container images and arguments to their upstream references.
func normalizeTypedPodSpecImages(podSpec *corev1.PodSpec) bool {
	var changed bool
	for i := range podSpec.InitContainers {
		if normalized := canonicalImageRef(podSpec.InitContainers[i].Image); normalized != podSpec.InitContainers[i].Image {
			podSpec.InitContainers[i].Image = normalized
			changed = true
		}
		changed = unmirrorArgs(podSpec.InitContainers[i].Args) || changed
	}
	for i := range podSpec.Containers {
		if normalized := canonicalImageRef(podSpec.Containers[i].Image); normalized != podSpec.Containers[i].Image {
			podSpec.Containers[i].Image = normalized
			changed = true
		}
		changed = unmirrorArgs(podSpec.Containers[i].Args) || changed
	}
	for i := range podSpec.EphemeralContainers {
		if normalized := canonicalImageRef(podSpec.EphemeralContainers[i].Image); normalized != podSpec.EphemeralContainers[i].Image {
			podSpec.EphemeralContainers[i].Image = normalized
			changed = true
		}
		changed = unmirrorArgs(podSpec.EphemeralContainers[i].Args) || changed
	}
	return changed
}

// canonicalImageRef returns the explicit upstream form of an image reference,
// without the captured cluster's component image mirror or Docker Hub
// shorthand.
func canonicalImageRef(image string) string {
	return pipeline.NormalizeImageRef(pipeline.UnmirrorImageRef(image))
}

// unmirrorArgs resets the mirrored image references in container arguments,
// reporting whether any changed.
func unmirrorArgs(args []string) bool {
	var changed bool
	for i, arg := range args {
		if unmirrored := unmirrorArg(arg); unmirrored != arg {
			args[i] = unmirrored
			changed = true
		}
	}
	return changed
}

// unmirrorArg resets a container argument that is, or sets a flag to, a
// mirrored image reference, such as --extProcImage=<mirror>/<upstream>.
func unmirrorArg(arg string) string {
	if flag, value, ok := strings.Cut(arg, "="); ok {
		return flag + "=" + pipeline.UnmirrorImageRef(value)
	}
	return pipeline.UnmirrorImageRef(arg)
}

// imageRefFields are the JSON fields that hold an image reference, or the
// registry part of one, in Kubernetes objects and component chart values.
var imageRefFields = []string{"image", "repository", "registry"}

// unmirrorImageFields resets the captured cluster's component image mirror
// references in a JSON object to their upstream references. pkg/netsyseed
// mirrors them again for the target cluster.
func unmirrorImageFields(obj map[string]any) bool {
	return unmirrorImageRefs(obj)
}

// unmirrorImageRefs resets mirrored image references in the image reference
// fields of a decoded JSON value and everything nested in it.
func unmirrorImageRefs(value any) bool {
	var changed bool
	switch v := value.(type) {
	case map[string]any:
		for key, child := range v {
			if ref, ok := child.(string); ok && slices.Contains(imageRefFields, key) {
				if upstream := pipeline.UnmirrorImageRef(ref); upstream != ref {
					v[key] = upstream
					changed = true
				}
				continue
			}
			changed = unmirrorImageRefs(child) || changed
		}
	case []any:
		for _, child := range v {
			changed = unmirrorImageRefs(child) || changed
		}
	}
	return changed
}

// preferDualStackService mutates a JSON Service to prefer dual-stack networking
// while preserving its existing cluster IP allocation.
func preferDualStackService(obj map[string]any) bool {
	spec, ok := obj["spec"].(map[string]any)
	if !ok {
		return false
	}
	return setServiceDualStackFields(spec, "", "")
}

// preferDualStackServiceObject mutates a typed Service to prefer dual-stack
// networking while preserving its existing cluster IP allocation.
func preferDualStackServiceObject(obj runtime.Object) bool {
	service := obj.(*corev1.Service)
	return setTypedServiceDualStackFields(&service.Spec, "", "")
}

// normalizeGeneratedServiceClusterIP replaces a generated JSON Service IPv4
// cluster IP with the next deterministic seed IP.
func normalizeGeneratedServiceClusterIP(obj map[string]any) bool {
	metadata, ok := obj["metadata"].(map[string]any)
	if !ok {
		return false
	}
	namespace, _ := metadata["namespace"].(string)
	name, _ := metadata["name"].(string)
	if namespace == "default" && name == "kubernetes" {
		return false
	}
	if namespace == "platform-coredns" && name == "platform-coredns" {
		return false
	}
	spec, ok := obj["spec"].(map[string]any)
	if !ok {
		return false
	}
	clusterIP, ok := spec["clusterIP"].(string)
	addr, err := netip.ParseAddr(clusterIP)
	if !ok || err != nil || !addr.Unmap().Is4() {
		return false
	}
	ip := nextGeneratedServiceClusterIP()
	if spec["clusterIP"] == ip && stringSliceEqual(spec["clusterIPs"], []string{ip}) {
		return false
	}
	spec["clusterIP"] = ip
	spec["clusterIPs"] = []string{ip}
	return true
}

// normalizeGeneratedServiceClusterIPObject replaces a generated typed Service
// IPv4 cluster IP with the next deterministic seed IP.
func normalizeGeneratedServiceClusterIPObject(obj runtime.Object) bool {
	service := obj.(*corev1.Service)
	if service.Namespace == "default" && service.Name == "kubernetes" {
		return false
	}
	if service.Namespace == "platform-coredns" && service.Name == "platform-coredns" {
		return false
	}
	addr, err := netip.ParseAddr(service.Spec.ClusterIP)
	if err != nil || !addr.Unmap().Is4() {
		return false
	}
	ip := nextGeneratedServiceClusterIP()
	if service.Spec.ClusterIP == ip && slices.Equal(service.Spec.ClusterIPs, []string{ip}) {
		return false
	}
	service.Spec.ClusterIP = ip
	service.Spec.ClusterIPs = []string{ip}
	return true
}

// nextGeneratedServiceClusterIP returns the next deterministic generated
// Service IPv4 address in the Podplane seed range.
func nextGeneratedServiceClusterIP() string {
	next := nextGeneratedServiceIP.Add(1) - 1
	if next > lastGeneratedServiceIP {
		panic(fmt.Sprintf("too many generated Service cluster IPs: exceeded 198.18.0.%d", lastGeneratedServiceIP))
	}
	return fmt.Sprintf("198.18.0.%d", next)
}

// setServiceDualStack returns a JSON Service transform for services whose
// cluster IPs are part of the seed template.
func setServiceDualStack(ipv4, ipv6 string) func(map[string]any) bool {
	return func(obj map[string]any) bool {
		if obj["kind"] != "Service" || obj["apiVersion"] != "v1" {
			return false
		}
		spec, ok := obj["spec"].(map[string]any)
		if !ok {
			return false
		}
		return setServiceDualStackFields(spec, ipv4, ipv6)
	}
}

// setServiceDualStackObject returns a typed Service transform for services whose
// cluster IPs are part of the seed template.
func setServiceDualStackObject(ipv4, ipv6 string) func(runtime.Object) bool {
	return func(obj runtime.Object) bool {
		service := obj.(*corev1.Service)
		return setTypedServiceDualStackFields(&service.Spec, ipv4, ipv6)
	}
}

// setServiceDualStackFields mutates a JSON Service spec toward the Podplane
// seed's preferred dual-stack shape.
func setServiceDualStackFields(spec map[string]any, ipv4, ipv6 string) bool {
	var changed bool
	if !stringSliceEqual(spec["ipFamilies"], []string{"IPv4", "IPv6"}) {
		spec["ipFamilies"] = []string{"IPv4", "IPv6"}
		changed = true
	}
	if spec["ipFamilyPolicy"] != "PreferDualStack" {
		spec["ipFamilyPolicy"] = "PreferDualStack"
		changed = true
	}
	if ipv4 != "" && spec["clusterIP"] != ipv4 {
		spec["clusterIP"] = ipv4
		changed = true
	}
	if ipv4 != "" {
		clusterIPs := []string{ipv4}
		if ipv6 != "" {
			clusterIPs = append(clusterIPs, ipv6)
		}
		if !stringSliceEqual(spec["clusterIPs"], clusterIPs) {
			spec["clusterIPs"] = clusterIPs
			changed = true
		}
	}
	return changed
}

// setTypedServiceDualStackFields mutates a Service spec toward the Podplane
// seed's preferred dual-stack shape.
func setTypedServiceDualStackFields(spec *corev1.ServiceSpec, ipv4, ipv6 string) bool {
	var changed bool
	wantFamilies := []corev1.IPFamily{corev1.IPv4Protocol, corev1.IPv6Protocol}
	if !slices.Equal(spec.IPFamilies, wantFamilies) {
		spec.IPFamilies = wantFamilies
		changed = true
	}
	wantPolicy := corev1.IPFamilyPolicyPreferDualStack
	if spec.IPFamilyPolicy == nil || *spec.IPFamilyPolicy != wantPolicy {
		spec.IPFamilyPolicy = &wantPolicy
		changed = true
	}
	if ipv4 != "" && spec.ClusterIP != ipv4 {
		spec.ClusterIP = ipv4
		changed = true
	}
	if ipv4 != "" {
		clusterIPs := []string{ipv4}
		if ipv6 != "" {
			clusterIPs = append(clusterIPs, ipv6)
		}
		if !slices.Equal(spec.ClusterIPs, clusterIPs) {
			spec.ClusterIPs = clusterIPs
			changed = true
		}
	}
	return changed
}

// removeComponentsGitSecretRef clears bootstrap-local Flux Git credentials
// secret references.
func removeComponentsGitSecretRef(obj map[string]any) bool {
	spec, ok := obj["spec"].(map[string]any)
	if !ok {
		return false
	}
	if _, ok := spec["secretRef"]; !ok {
		return false
	}
	delete(spec, "secretRef")
	return true
}

// scrubPlatformComponentsValues removes the captured cluster's identity,
// Secrets providers, registry storage, static DNS records, ingress domains, and
// component image mirror from the platform-components HelmRelease.
// pkg/netsyseed merges in the target cluster's.
func scrubPlatformComponentsValues(obj map[string]any) bool {
	values := []string{"spec", "values", "platform", "components", "values"}
	changed := scrubSourceGatewayAt(obj, slices.Concat(values, []string{"sourcegateway"}))
	changed = scrubAgentRouterAt(obj, slices.Concat(values, []string{"agent-router"})) || changed
	changed = scrubOperatorConfigAt(obj, slices.Concat(values, []string{"podplane-operator"})) || changed
	changed = scrubZotRegistryAt(obj, slices.Concat(values, []string{"zot-registry"})) || changed
	changed = scrubCoreDNSAt(obj, slices.Concat(values, []string{"coredns"})) || changed
	changed = scrubEnvoyGatewayAt(obj, slices.Concat(values, []string{"envoy-gateway"})) || changed
	changed = deleteNestedKey(obj, []string{"spec", "values", "platform", "components"}, "imageMirror") || changed
	for _, kind := range providerCAKinds {
		changed = scrubProviderCAAt(obj, slices.Concat(values, []string{"secrets-store-csi-provider-" + kind}), kind) || changed
	}
	return changed
}

// providerCAKinds are the Secrets Store CSI provider charts that mount each
// Secrets provider's CA certificate from a ConfigMap named after the provider.
var providerCAKinds = []string{"openbao", "vault"}

// providerCAVolumePrefix starts the name of each CSI provider CA volume.
const providerCAVolumePrefix = "provider-ca-"

// scrubOperatorConfigAt removes the captured cluster's identity (cluster ID,
// OIDC issuer and client, and SPIFFE trust domain) and Secrets providers from
// podplane-operator chart values at path. The target cluster supplies its own.
func scrubOperatorConfigAt(obj map[string]any, path []string) bool {
	path = slices.Concat(path, []string{"podplane", "operator", "config"})
	changed := deleteNestedKey(obj, path, "cluster")
	secrets := slices.Concat(path, []string{"secrets"})
	changed = deleteNestedKey(obj, secrets, "providers") || changed
	return deleteNestedKey(obj, secrets, "defaultProvider") || changed
}

// scrubProviderCAAt removes the captured cluster's provider CA certificates,
// volumes, and mounts from CSI provider chart values of kind at path.
func scrubProviderCAAt(obj map[string]any, path []string, kind string) bool {
	changed := deleteNestedKey(obj, slices.Concat(path, []string{"podplane", "secrets"}), "providers")
	csi := slices.Concat(path, []string{kind, "csi"})
	changed = deleteNestedListItems(obj, csi, "volumes", isProviderCAVolume) || changed
	return deleteNestedListItems(obj, csi, "volumeMounts", isProviderCAVolume) || changed
}

// scrubOperatorValues removes the captured cluster's identity and Secrets
// providers from the podplane-operator HelmRelease.
func scrubOperatorValues(obj map[string]any) bool {
	return scrubOperatorConfigAt(obj, []string{"spec", "values"})
}

// scrubProviderCAValues returns a transform that removes the captured
// cluster's provider CA values from a CSI provider HelmRelease of kind.
func scrubProviderCAValues(kind string) pipeline.JSONTransform {
	return func(obj map[string]any) bool {
		return scrubProviderCAAt(obj, []string{"spec", "values"}, kind)
	}
}

// removeProviderCAVolumes removes the captured cluster's provider CA volumes
// and mounts from a JSON CSI provider DaemonSet. pkg/netsyseed adds the target
// cluster's.
func removeProviderCAVolumes(obj map[string]any) bool {
	changed := deleteNestedListItems(obj, []string{"spec", "template", "spec"}, "volumes", isProviderCAVolume)
	var containers []any
	if podSpec, ok := nestedMap(obj, "spec", "template", "spec"); ok {
		containers, _ = podSpec["containers"].([]any)
	}
	for _, item := range containers {
		if container, ok := item.(map[string]any); ok {
			changed = deleteNestedListItems(container, nil, "volumeMounts", isProviderCAVolume) || changed
		}
	}
	return changed
}

// removeProviderCAVolumesObject removes the captured cluster's provider CA
// volumes and mounts from a typed CSI provider DaemonSet.
func removeProviderCAVolumesObject(obj runtime.Object) bool {
	podSpec := &obj.(*appsv1.DaemonSet).Spec.Template.Spec
	isCA := func(name string) bool { return strings.HasPrefix(name, providerCAVolumePrefix) }
	before := len(podSpec.Volumes)
	podSpec.Volumes = slices.DeleteFunc(podSpec.Volumes, func(v corev1.Volume) bool { return isCA(v.Name) })
	changed := len(podSpec.Volumes) != before
	for i := range podSpec.Containers {
		mounts := podSpec.Containers[i].VolumeMounts
		podSpec.Containers[i].VolumeMounts = slices.DeleteFunc(mounts, func(m corev1.VolumeMount) bool { return isCA(m.Name) })
		changed = len(podSpec.Containers[i].VolumeMounts) != len(mounts) || changed
	}
	return changed
}

// isProviderCAVolume reports whether a JSON volume or volume mount is a CSI
// provider CA volume.
func isProviderCAVolume(item any) bool {
	volume, _ := item.(map[string]any)
	name, _ := volume["name"].(string)
	return strings.HasPrefix(name, providerCAVolumePrefix)
}

// scrubZotRegistryAt removes the captured cluster's registry hostname, OIDC
// issuer, audience, and CA, and object storage from zot-registry chart values
// at path.
func scrubZotRegistryAt(obj map[string]any, path []string) bool {
	path = slices.Concat(path, []string{"platform", "zotRegistry"})
	changed := deleteNestedKey(obj, path, "registryHostname")
	changed = deleteNestedKey(obj, path, "oidc") || changed
	return deleteNestedKey(obj, path, "storage") || changed
}

// scrubZotValues removes the captured cluster's registry hostname, OIDC
// settings, and object storage from the zot-registry HelmRelease.
func scrubZotValues(obj map[string]any) bool {
	return scrubZotRegistryAt(obj, []string{"spec", "values"})
}

// scrubCoreDNSAt removes the captured cluster's static DNS records, which name
// its host address, from coredns chart values at path.
func scrubCoreDNSAt(obj map[string]any, path []string) bool {
	return deleteNestedKey(obj, slices.Concat(path, []string{"platform", "coredns"}), "staticRecords")
}

// scrubCoreDNSValues removes the captured cluster's static DNS records from
// the coredns HelmRelease.
func scrubCoreDNSValues(obj map[string]any) bool {
	return scrubCoreDNSAt(obj, []string{"spec", "values"})
}

// scrubEnvoyGatewayAt removes the captured cluster's ingress domains from
// envoy-gateway chart values at path.
func scrubEnvoyGatewayAt(obj map[string]any, path []string) bool {
	return deleteNestedKey(obj, slices.Concat(path, []string{"platform", "envoyGateway", "ingress"}), "domains")
}

// scrubEnvoyGatewayValues removes the captured cluster's ingress domains from
// the envoy-gateway HelmRelease.
func scrubEnvoyGatewayValues(obj map[string]any) bool {
	return scrubEnvoyGatewayAt(obj, []string{"spec", "values"})
}

// removeIngressListeners removes the HTTPS listeners, which name the captured
// cluster's ingress domains, from the platform Gateway. pkg/netsyseed adds the
// target cluster's.
func removeIngressListeners(obj map[string]any) bool {
	return deleteNestedListItems(obj, []string{"spec"}, "listeners", func(item any) bool {
		listener, _ := item.(map[string]any)
		return listener["protocol"] == "HTTPS"
	})
}

// removeIngressCertificateArgs removes the SDS arguments that name the
// captured cluster's ingress domains from the platform EnvoyProxy's
// containers. pkg/netsyseed adds the target cluster's.
func removeIngressCertificateArgs(obj map[string]any) bool {
	var containers []any
	if podSpec, ok := nestedMap(obj, "spec", "provider", "kubernetes", "envoyDaemonSet", "patch", "value", "spec", "template", "spec"); ok {
		containers, _ = podSpec["containers"].([]any)
	}
	var changed bool
	for _, item := range containers {
		if container, ok := item.(map[string]any); ok {
			changed = deleteNestedListItems(container, nil, "args", isIngressCertificateArg) || changed
		}
	}
	return changed
}

// isIngressCertificateArg reports whether a JSON container argument names
// ingress certificates by domain.
func isIngressCertificateArg(item any) bool {
	arg, _ := item.(string)
	for _, flag := range []string{"--node-certificate=", "--domain-certificate=", "--certificate="} {
		if strings.HasPrefix(arg, flag) {
			return true
		}
	}
	return false
}

// emptyFile empties a captured ConfigMap file whose whole content is specific
// to the captured cluster. pkg/netsyseed renders the target cluster's.
func emptyFile(file string) (string, bool) {
	return "", file != ""
}

// resetConfigFile returns a transform that applies reset to the JSON config
// file a JSON ConfigMap holds under config.json.
func resetConfigFile(reset func(map[string]any) bool) pipeline.JSONTransform {
	return rewriteDataFile("config.json", func(config string) (string, bool) {
		return resetJSONDocument(config, reset)
	})
}

// resetConfigFileObject returns a transform that applies reset to the JSON
// config file a typed ConfigMap holds under config.json.
func resetConfigFileObject(reset func(map[string]any) bool) pipeline.ProtobufTransform {
	return rewriteDataFileObject("config.json", func(config string) (string, bool) {
		return resetJSONDocument(config, reset)
	})
}

// rewriteDataFile returns a transform that applies rewrite to the file a JSON
// ConfigMap holds under name.
func rewriteDataFile(name string, rewrite func(string) (string, bool)) pipeline.JSONTransform {
	return func(obj map[string]any) bool {
		data, _ := obj["data"].(map[string]any)
		file, ok := data[name].(string)
		if !ok {
			return false
		}
		file, changed := rewrite(file)
		if changed {
			data[name] = file
		}
		return changed
	}
}

// rewriteDataFileObject returns a transform that applies rewrite to the file a
// typed ConfigMap holds under name.
func rewriteDataFileObject(name string, rewrite func(string) (string, bool)) pipeline.ProtobufTransform {
	return func(obj runtime.Object) bool {
		configMap := obj.(*corev1.ConfigMap)
		file, ok := configMap.Data[name]
		if !ok {
			return false
		}
		file, changed := rewrite(file)
		if changed {
			configMap.Data[name] = file
		}
		return changed
	}
}

// unmirrorYAMLImages resets the captured cluster's component image mirror
// references in the image fields of a YAML document to their upstream
// references, leaving the rest of the document byte for byte. pkg/netsyseed
// mirrors them again for the target cluster.
func unmirrorYAMLImages(document string) (string, bool) {
	lines := strings.Split(document, "\n")
	var changed bool
	for i, line := range lines {
		field, ref, ok := strings.Cut(line, "image: ")
		if !ok || strings.Trim(field, " -") != "" {
			continue
		}
		if upstream := pipeline.UnmirrorImageRef(ref); upstream != ref {
			lines[i] = field + "image: " + upstream
			changed = true
		}
	}
	return strings.Join(lines, "\n"), changed
}

// resetJSONDocument applies reset to a JSON object document and returns it
// re-encoded. A document that is not a JSON object is returned unchanged.
func resetJSONDocument(document string, reset func(map[string]any) bool) (string, bool) {
	var obj map[string]any
	if err := json.Unmarshal([]byte(document), &obj); err != nil || !reset(obj) {
		return document, false
	}
	encoded, err := json.Marshal(obj)
	if err != nil {
		return document, false
	}
	return string(encoded), true
}

// resetOperatorConfig removes the cluster identity and Secrets providers from
// podplane-operator config, which pkg/netsyseed later sets for the target
// cluster.
func resetOperatorConfig(config map[string]any) bool {
	changed := deleteNestedKey(config, nil, "cluster")
	changed = deleteNestedKey(config, []string{"secrets"}, "providers") || changed
	return deleteNestedKey(config, []string{"secrets"}, "default_provider") || changed
}

// resetZotConfig removes bearer token auth, which names the captured cluster's
// registry hostname and OIDC issuers, and the storage driver, which names its
// object storage, from zot config. pkg/netsyseed later sets them for the
// target cluster.
func resetZotConfig(config map[string]any) bool {
	changed := deleteNestedKey(config, []string{"http", "auth"}, "bearer")
	return deleteNestedKey(config, []string{"storage"}, "storageDriver") || changed
}

// Runtime provider selection is supplied by the target cluster, never captured.
func scrubSourceGatewayAt(obj map[string]any, path []string) bool {
	changed := deleteNestedKey(obj, append(path, "platform", "sourceGateway"), "providerName")
	return deleteNestedKey(obj, append(path, "sourcegateway"), "encryptionKey") || changed
}

func scrubSourceGatewayValues(obj map[string]any) bool {
	return scrubSourceGatewayAt(obj, []string{"spec", "values"})
}

func scrubSourceGatewayBinding(obj map[string]any) bool {
	return deleteNestedKey(obj, []string{"spec"}, "providerName")
}

// scrubAgentRouterValues removes the captured cluster's SPIFFE trust domain
// and MCP session encryption seeds from the agent-router HelmRelease.
func scrubAgentRouterValues(obj map[string]any) bool {
	return scrubAgentRouterAt(obj, []string{"spec", "values"})
}

// scrubAgentRouterAt removes the captured cluster's SPIFFE trust domain and MCP
// session encryption seeds from agent-router chart values at path.
// platform-components sets the trust domain from podplane-operator's.
func scrubAgentRouterAt(obj map[string]any, path []string) bool {
	changed := deleteNestedKey(obj, slices.Concat(path, []string{"platform", "agentRouter"}), "spiffeTrustDomain")
	session := slices.Concat(path, []string{"ai-gateway-helm", "controller", "mcp", "sessionEncryption"})
	changed = deleteNestedKey(obj, session, "seed") || changed
	changed = deleteNestedKey(obj, session, "existingSecret") || changed
	return deleteNestedKey(obj, slices.Concat(session, []string{"fallback"}), "seed") || changed
}

// deleteNestedKey deletes one key from a nested JSON object and prunes empty
// maps created by removing that key.
func deleteNestedKey(obj map[string]any, path []string, key string) bool {
	if len(path) == 0 {
		if _, ok := obj[key]; !ok {
			return false
		}
		delete(obj, key)
		return true
	}
	next, ok := obj[path[0]].(map[string]any)
	if !ok {
		return false
	}
	if !deleteNestedKey(next, path[1:], key) {
		return false
	}
	if len(next) == 0 {
		delete(obj, path[0])
	}
	return true
}

// nestedMap returns the JSON object at path in obj and reports whether there
// is one.
func nestedMap(obj map[string]any, path ...string) (map[string]any, bool) {
	for _, key := range path {
		next, ok := obj[key].(map[string]any)
		if !ok {
			return nil, false
		}
		obj = next
	}
	return obj, true
}

// deleteNestedListItems deletes the items drop matches from a nested JSON
// array, deleting the array once it is empty and pruning maps that leaves
// empty.
func deleteNestedListItems(obj map[string]any, path []string, key string, drop func(any) bool) bool {
	if len(path) == 0 {
		items, ok := obj[key].([]any)
		if !ok {
			return false
		}
		kept := slices.DeleteFunc(slices.Clone(items), drop)
		if len(kept) == len(items) {
			return false
		}
		if len(kept) == 0 {
			delete(obj, key)
		} else {
			obj[key] = kept
		}
		return true
	}
	next, ok := obj[path[0]].(map[string]any)
	if !ok {
		return false
	}
	if !deleteNestedListItems(next, path[1:], key, drop) {
		return false
	}
	if len(next) == 0 {
		delete(obj, path[0])
	}
	return true
}

// stringSliceEqual reports whether a JSON array value equals a string slice.
func stringSliceEqual(value any, want []string) bool {
	items, ok := value.([]any)
	if !ok {
		return false
	}
	return slices.EqualFunc(items, want, func(item any, want string) bool { return item == want })
}
