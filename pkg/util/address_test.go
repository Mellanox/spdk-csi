/*
Copyright (c) Arm Limited and Contributors.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package util

import "testing"

func TestTargetAddrFamily(t *testing.T) {
	tests := []struct {
		name       string
		address    string
		wantFamily string
	}{
		{name: "IPv4", address: "192.0.2.10", wantFamily: addrFamilyIPv4},
		{name: "compressed IPv6", address: "2001:db8::10", wantFamily: addrFamilyIPv6},
		{
			name:       "expanded IPv6",
			address:    "2001:0db8:0000:0000:0000:0000:0000:0010",
			wantFamily: addrFamilyIPv6,
		},
		{name: "hostname", address: "storage.example.com", wantFamily: addrFamilyIPv4},
		{name: "bracketed IPv6", address: "[2001:db8::10]", wantFamily: addrFamilyIPv4},
		{name: "IPv4-mapped IPv6", address: "::ffff:192.0.2.10", wantFamily: addrFamilyIPv4},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			family := targetAddrFamily(test.address)
			if family != test.wantFamily {
				t.Fatalf("targetAddrFamily(%q) = %q, want %q", test.address, family, test.wantFamily)
			}
		})
	}
}
