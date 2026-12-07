// Podplane <https://podplane.dev>
// Copyright The Podplane Authors
// SPDX-License-Identifier: Apache-2.0

package pipeline

import "testing"

// TestNormalizeImageRef verifies Docker Hub shorthand expansion and explicit
// registry preservation.
func TestNormalizeImageRef(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name  string
		image string
		want  string
	}{
		{name: "docker hub library shorthand", image: "caddy:2", want: "docker.io/library/caddy:2"},
		{name: "docker hub namespace shorthand", image: "coredns/coredns:v1.12.1", want: "docker.io/coredns/coredns:v1.12.1"},
		{name: "explicit registry", image: "ghcr.io/fluxcd/source-controller:v1.8.2", want: "ghcr.io/fluxcd/source-controller:v1.8.2"},
		{name: "explicit registry with port", image: "registry.local:5000/app:v1", want: "registry.local:5000/app:v1"},
		{name: "localhost registry", image: "localhost/app:v1", want: "localhost/app:v1"},
		{name: "trim whitespace", image: " caddy:2 ", want: "docker.io/library/caddy:2"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if got := NormalizeImageRef(tc.image); got != tc.want {
				t.Fatalf("NormalizeImageRef(%q) = %q, want %q", tc.image, got, tc.want)
			}
		})
	}
}

// TestUnmirrorImageRef verifies component mirror references become their
// upstream references while other references, including ones that only
// contain a mirror path segment, are kept.
func TestUnmirrorImageRef(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name  string
		image string
		want  string
	}{
		{name: "mirrored image", image: "default-registry.local/mirror/docker.io/envoyproxy/envoy:distroless-v1.39.1", want: "docker.io/envoyproxy/envoy:distroless-v1.39.1"},
		{name: "mirrored digest", image: "dev-registry.local:5000/mirror/quay.io/cilium/cilium:v1.16.3@sha256:62d2", want: "quay.io/cilium/cilium:v1.16.3@sha256:62d2"},
		{name: "mirrored registry", image: "default-registry.local/mirror/quay.io", want: "quay.io"},
		{name: "mirrored registry with slash", image: "default-registry.local/mirror/registry.k8s.io/", want: "registry.k8s.io/"},
		{name: "upstream image", image: "ghcr.io/fluxcd/source-controller:v1.8.2", want: "ghcr.io/fluxcd/source-controller:v1.8.2"},
		{name: "mirrored path without upstream registry", image: "default-registry.local/mirror/kept", want: "default-registry.local/mirror/kept"},
		{name: "organization named mirror", image: "ghcr.io/mirror/app:v1", want: "ghcr.io/mirror/app:v1"},
		{name: "docker hub namespace named mirror", image: "mirror/quay.io/app:v1", want: "mirror/quay.io/app:v1"},
		{name: "nested mirror path", image: "docker.io/team/mirror/quay.io/app:v1", want: "docker.io/team/mirror/quay.io/app:v1"},
		{name: "repository without host", image: "openbao/openbao-csi-provider", want: "openbao/openbao-csi-provider"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if got := UnmirrorImageRef(tc.image); got != tc.want {
				t.Fatalf("UnmirrorImageRef(%q) = %q, want %q", tc.image, got, tc.want)
			}
		})
	}
}
