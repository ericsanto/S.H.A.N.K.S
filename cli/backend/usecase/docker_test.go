package usecase

import (
	"strings"
	"testing"

	"github.com/ericsanto/S.H.A.N.K.S/cli/backend/models"
	"gopkg.in/yaml.v3"
)

func TestCreateComposeUsesDistributedRustFSForS3(t *testing.T) {
	config := storageTestCluster("s3")
	masterCompose := createMasterCompose(config)
	workerCompose := createWorkerCompose(*config.Datanodes[0], config)
	assertValidComposeYAML(t, masterCompose)
	assertValidComposeYAML(t, workerCompose)

	for _, compose := range []string{masterCompose, workerCompose} {
		for _, expected := range []string{
			"rustfs/rustfs:latest",
			"RUSTFS_VOLUMES: \"http://rustfs{0...2}:9000/data\"",
			"rustfs0:10.0.0.1",
			"rustfs1:10.0.0.2",
			"rustfs2:10.0.0.3",
		} {
			if !strings.Contains(compose, expected) {
				t.Fatalf("compose S3/RustFS não contém %q\n%s", expected, compose)
			}
		}
		if strings.Contains(compose, "minio") {
			t.Fatal("compose S3 não deve usar MinIO")
		}
	}

	if strings.Contains(masterCompose, "namenode_data:/home") || strings.Contains(workerCompose, "datanode_data:/home") {
		t.Fatal("compose S3 não deve criar volumes HDFS")
	}
}

func TestCreateComposeKeepsHDFSVolumes(t *testing.T) {
	config := storageTestCluster("hdfs")
	masterCompose := createMasterCompose(config)
	workerCompose := createWorkerCompose(*config.Datanodes[0], config)
	assertValidComposeYAML(t, masterCompose)
	assertValidComposeYAML(t, workerCompose)

	if !strings.Contains(masterCompose, "namenode_data:/home") {
		t.Fatal("compose HDFS deve persistir os dados do NameNode")
	}
	if !strings.Contains(workerCompose, "datanode_data:/home") {
		t.Fatal("compose HDFS deve persistir os dados do DataNode")
	}
	if strings.Contains(masterCompose, "rustfs/rustfs") || strings.Contains(workerCompose, "rustfs/rustfs") {
		t.Fatal("compose HDFS não deve iniciar RustFS")
	}
}

func TestValidateDistributedRustFSStorage(t *testing.T) {
	config := storageTestCluster("s3")
	if err := validateStorageConfig(config); err != nil {
		t.Fatalf("configuração RustFS válida foi rejeitada: %v", err)
	}

	config.Storage.Machines = []string{"datanode1", "desconhecido"}
	if err := validateStorageConfig(config); err == nil {
		t.Fatal("configuração RustFS sem master e com máquina desconhecida deveria ser rejeitada")
	}
}

func storageTestCluster(storageType string) models.Cluster {
	return models.Cluster{
		Namenode: models.Namenode{Name: "master", IP: "10.0.0.1"},
		Datanodes: []*models.Datanode{
			{Name: "datanode1", IP: "10.0.0.2"},
			{Name: "datanode2", IP: "10.0.0.3"},
		},
		Storage: models.Storage{
			Type:     storageType,
			Machines: []string{"master", "datanode1", "datanode2"},
		},
	}
}

func assertValidComposeYAML(t *testing.T, compose string) {
	t.Helper()

	var parsed map[string]any
	if err := yaml.Unmarshal([]byte(compose), &parsed); err != nil {
		t.Fatalf("compose gerado não é YAML válido: %v\n%s", err, compose)
	}
	if _, ok := parsed["services"]; !ok {
		t.Fatal("compose gerado não contém services")
	}
}
