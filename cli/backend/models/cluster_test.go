package models

import (
	"os"
	"path/filepath"
	"testing"

	"gopkg.in/yaml.v3"
)

func TestCreateFileTopologyDataUsesProvidedPath(t *testing.T) {
	topologyDataPath := filepath.Join(t.TempDir(), "topology.data")
	cluster := Cluster{}

	if err := cluster.CreateFileTopologyData(topologyDataPath); err != nil {
		t.Fatalf("não foi possível criar topology.data: %v", err)
	}

	if _, err := os.Stat(topologyDataPath); err != nil {
		t.Fatalf("topology.data não foi criado no caminho informado: %v", err)
	}
}

func TestNormalizeReplicationFactor(t *testing.T) {
	twoDatanodes := []*Datanode{{Name: "datanode1"}, {Name: "datanode2"}}

	tests := []struct {
		name      string
		factor    int
		datanodes []*Datanode
		want      int
		wantErr   bool
	}{
		{name: "ausente usa o padrão", factor: 0, want: DefaultReplicationFactor},
		{name: "ausente sem datanodes usa o padrão", factor: 0, datanodes: nil, want: 1},
		{name: "igual ao total de nós", factor: 3, datanodes: twoDatanodes, want: 3},
		{name: "menor que o total de nós", factor: 2, datanodes: twoDatanodes, want: 2},
		{name: "maior que o total de nós", factor: 4, datanodes: twoDatanodes, wantErr: true},
		{name: "maior que o total sem datanodes", factor: 2, datanodes: nil, wantErr: true},
		{name: "negativo", factor: -1, datanodes: twoDatanodes, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cluster := Cluster{ReplicationFactor: tt.factor, Datanodes: tt.datanodes}

			err := cluster.NormalizeReplicationFactor()
			if tt.wantErr {
				if err == nil {
					t.Fatalf("esperava erro para replication_factor=%d com %d nós", tt.factor, len(tt.datanodes)+1)
				}
				return
			}
			if err != nil {
				t.Fatalf("erro inesperado: %v", err)
			}
			if cluster.ReplicationFactor != tt.want {
				t.Fatalf("replication_factor = %d, esperado %d", cluster.ReplicationFactor, tt.want)
			}
		})
	}
}

func TestCreateBufferRackMachinesWritesOneLinePerNode(t *testing.T) {
	lagarto, india, unknown := "lagarto", "india", "marte"
	cluster := Cluster{
		Namenode: Namenode{Name: "master", IP: "10.0.0.1", Rack: &lagarto},
		Datanodes: []*Datanode{
			{Name: "datanode1", IP: "10.0.0.2", Rack: &lagarto},
			{Name: "datanode2", IP: "10.0.0.3", Rack: &india},
			{Name: "datanode3", IP: "10.0.0.4", Rack: &unknown},
			{Name: "datanode4", IP: "10.0.0.5"},
		},
		Racks: map[string][]string{
			"br":  {"lagarto", "aracaju"},
			"aws": {"india"},
		},
	}

	got, err := cluster.createBufferRackMachines()
	if err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}

	want := "10.0.0.2 /br/lagarto\n" +
		"10.0.0.3 /aws/india\n" +
		"10.0.0.4 /default-rack\n" +
		"10.0.0.1 /br/lagarto\n"
	if got != want {
		t.Fatalf("topology.data inesperado:\n%s\nesperado:\n%s", got, want)
	}
}

func TestVerifyRackDefinedWithoutRack(t *testing.T) {
	if rack := (&Datanode{Name: "datanode1"}).VerifyRackDefined(); rack != nil {
		t.Fatalf("esperava nil para datanode sem rack, veio %q", *rack)
	}
	if rack := (&Namenode{Name: "master"}).VerifyRackDefined(); rack != nil {
		t.Fatalf("esperava nil para namenode sem rack, veio %q", *rack)
	}
}

func TestValidateRacks(t *testing.T) {
	valid := Cluster{Racks: map[string][]string{"br": {"lagarto", "aracaju"}, "aws": {"india"}}}
	if err := valid.ValidateRacks(); err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}

	duplicated := Cluster{Racks: map[string][]string{"br": {"lagarto"}, "aws": {"lagarto"}}}
	if err := duplicated.ValidateRacks(); err == nil {
		t.Fatal("esperava erro para rack repetido em dois grupos")
	}
}

func TestRacksYAMLAsList(t *testing.T) {
	var cluster Cluster
	input := "racks:\n  br: [lagarto, aracaju]\n  aws:\n    - india\n"
	if err := yaml.Unmarshal([]byte(input), &cluster); err != nil {
		t.Fatalf("não foi possível ler racks como lista: %v", err)
	}
	if got := cluster.resolveRackPath("india"); got != "/aws/india" {
		t.Fatalf("resolveRackPath(india) = %q, esperado /aws/india", got)
	}
}
