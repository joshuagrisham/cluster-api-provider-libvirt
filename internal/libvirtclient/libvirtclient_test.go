package libvirtclient

import (
	"encoding/xml"
	"strings"
	"testing"
)

func TestDomainXMLCPU(t *testing.T) {
	tests := []struct {
		name, mode, model, want string
	}{
		{name: "hypervisor default when unset"},
		{name: "host-passthrough", mode: "host-passthrough", want: "<cpu mode='host-passthrough'/>"},
		{name: "host-model", mode: "host-model", want: "<cpu mode='host-model'/>"},
		{name: "maximum", mode: "maximum", want: "<cpu mode='maximum'/>"},
		{name: "custom", mode: "custom", model: "Skylake-Client", want: "<model fallback='forbid'>Skylake-Client</model>"},
		{name: "escapes values", mode: "custom", model: "</model><evil>", want: "&lt;/model&gt;&lt;evil&gt;"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			vm := LibvirtClientMachine{Name: "vm", NetworkName: "net", CPU: 2, Memory: 1024, CPUMode: tt.mode, CPUModel: tt.model}
			got := vm.domainXML("/disk.qcow2", "/cloudinit.iso")

			var domain struct {
				VCPU  int `xml:"vcpu"`
				Disks []struct {
					Source struct {
						File string `xml:"file,attr"`
					} `xml:"source"`
				} `xml:"devices>disk"`
			}
			if err := xml.Unmarshal([]byte(got), &domain); err != nil {
				t.Fatalf("invalid XML: %v\n%s", err, got)
			}
			if domain.VCPU != 2 || len(domain.Disks) != 2 ||
				domain.Disks[0].Source.File != "/disk.qcow2" || domain.Disks[1].Source.File != "/cloudinit.iso" {
				t.Errorf("unexpected domain: %+v\n%s", domain, got)
			}
			if tt.want == "" && strings.Contains(got, "<cpu") {
				t.Errorf("expected no <cpu> element:\n%s", got)
			}
			if !strings.Contains(got, tt.want) {
				t.Errorf("expected %q in:\n%s", tt.want, got)
			}
		})
	}
}
