package models

import "fmt"

type Cluster struct {
	Namenode          Namenode    `yaml:"namenode"`
	Datanodes         []*Datanode `yaml:"datanodes"`
	Storage           Storage     `yaml:"storage"`
	ReplicationFactor int         `yaml:"replication_factor"`
}

const DefaultReplicationFactor = 1

// NormalizeReplicationFactor aplica o padrão quando replication_factor não foi
// informado e garante que o valor seja compatível com o número de nós HDFS
// (a master também roda um DataNode, por isso conta como nó).
func (c *Cluster) NormalizeReplicationFactor() error {
	if c.ReplicationFactor == 0 {
		c.ReplicationFactor = DefaultReplicationFactor
	}

	if c.ReplicationFactor < 0 {
		return fmt.Errorf("replication_factor inválido (%d): o valor deve ser maior ou igual a 1", c.ReplicationFactor)
	}

	totalNodes := len(c.Datanodes) + 1
	if c.ReplicationFactor > totalNodes {
		return fmt.Errorf("o fator de replicação (%d) é maior que o número de nós disponíveis (%d). Reduza o fator de replicação ou adicione mais nós ao cluster", c.ReplicationFactor, totalNodes)
	}

	return nil
}
