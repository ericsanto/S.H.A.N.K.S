package usecase

import (
	"strings"
	"testing"

	"github.com/ericsanto/S.H.A.N.K.S/cli/backend/models"
)

func TestBuildYarnEnvWithMasterGPU(t *testing.T) {
	env := buildYarnEnv(models.Namenode{
		YarnLimit:          "6000",
		YarnLimitCPUVcores: "4",
		GPU:                true,
	}, nil, "minio", 2)

	if !strings.Contains(env, "master_GPU=true\n") {
		t.Fatal("o ambiente do YARN não habilitou a GPU da master")
	}
}

func TestBuildYarnEnvWithoutMasterGPU(t *testing.T) {
	env := buildYarnEnv(models.Namenode{
		YarnLimit:          "6000",
		YarnLimitCPUVcores: "4",
	}, nil, "minio", 2)

	if strings.Contains(env, "master_GPU=") {
		t.Fatal("o ambiente do YARN habilitou GPU para uma master sem gpu: true")
	}
}

func TestBuildYarnEnvWritesReplicationFactor(t *testing.T) {
	env := buildYarnEnv(models.Namenode{YarnLimit: "6000", YarnLimitCPUVcores: "4"}, nil, "hdfs", 3)

	if !strings.Contains(env, "REPLICATION=3\n") {
		t.Fatal("o ambiente não contém o fator de replicação configurado")
	}
}
