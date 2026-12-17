// Copyright 2026 the generic-device-plugin authors
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package main

import (
	"strings"
	"testing"
)

func TestResourceName(t *testing.T) {
	for _, tc := range []struct {
		name       string
		domain     string
		deviceType string
		out        string
		invalid    bool
	}{
		{
			name:       "hyphen",
			domain:     "devic.es",
			deviceType: "serial-usb",
			out:        "devic.es/serial-usb",
		},
		{
			name:       "underscore",
			domain:     "smarter-devices",
			deviceType: "net_tun",
			out:        "smarter-devices/net_tun",
		},
		{
			name:       "dot",
			domain:     "devic.es",
			deviceType: "video.0",
			out:        "devic.es/video.0",
		},
		{
			name:       "uppercase",
			domain:     "devic.es",
			deviceType: "Video",
			out:        "devic.es/Video",
		},
		{
			name:       "single character",
			domain:     "devic.es",
			deviceType: "a",
			out:        "devic.es/a",
		},
		{
			name:       "empty",
			domain:     "devic.es",
			deviceType: "",
			invalid:    true,
		},
		{
			name:       "leading hyphen",
			domain:     "devic.es",
			deviceType: "-tun",
			invalid:    true,
		},
		{
			name:       "trailing underscore",
			domain:     "devic.es",
			deviceType: "tun_",
			invalid:    true,
		},
		{
			name:       "slash",
			domain:     "devic.es",
			deviceType: "net/tun",
			invalid:    true,
		},
		{
			name:       "space",
			domain:     "devic.es",
			deviceType: "net tun",
			invalid:    true,
		},
		{
			name:       "too long",
			domain:     "devic.es",
			deviceType: strings.Repeat("a", 64),
			invalid:    true,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			out, err := resourceName(tc.domain, tc.deviceType)
			if (err != nil) != tc.invalid {
				t.Errorf("expected invalid %t; got error %v", tc.invalid, err)
			}
			if out != tc.out {
				t.Errorf("expected %q; got %q", tc.out, out)
			}
		})
	}
}
