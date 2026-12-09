package models

import (
	"fmt"
	"os"
	"strings"
)

type Cluster struct {
	Namenode          Namenode                       `yaml:"namenode"`
	Datanodes         []*Datanode                    `yaml:"datanodes"`
	Storage           Storage                        `yaml:"storage"`
	ReplicationFactor int                            `yaml:"replication_factor"`
	Racks             map[string]map[string]struct{} `yaml:"racks"`
}

func (c *Cluster) CreateFileTopologyData(filePath string) error {

	// Verifica se o arquivo já existe
	if _, err := os.Stat(filePath); err == nil {
		// O arquivo existe, então vamos removê-lo
		err = os.Remove(filePath)
		if err != nil {
			return fmt.Errorf("erro ao remover o arquivo existente: %v", err)
		}
	} else if !os.IsNotExist(err) {
		// Se o erro não for "arquivo não existe", retornamos o erro
		return fmt.Errorf("erro ao verificar a existência do arquivo: %v", err)
	}

	arquivo, err := os.Create(filePath)
	if err != nil {
		return fmt.Errorf("erro ao criar o arquivo: %v", err)
	}
	defer arquivo.Close() // Fecha o arquivo no final da função

	texto, err := c.createBufferRackMachines()
	if err != nil {
		return fmt.Errorf("erro ao criar o buffer de racks: %v", err)
	}
	_, err = arquivo.WriteString(texto)
	if err != nil {
		return fmt.Errorf("erro ao escrever no arquivo: %v", err)
	}

	return nil

}

func (c *Cluster) createBufferRackMachines() (string, error) {

	var stringBuffer strings.Builder

	for _, datanode := range c.Datanodes {

		if datanode.Rack != nil && *datanode.Rack != "" {

			for k, v := range c.Racks {
				if _, ok := v[*datanode.Rack]; ok {
					stringBuffer.WriteString(datanode.IP + " " + "/" + k + "/" + *datanode.Rack + "\n")
				} else {
					stringBuffer.WriteString(datanode.IP + " " + "/default-rack" + "\n")
				}
			}
		}

	}

	if c.Namenode.Rack != nil && *c.Namenode.Rack != "" {

		for k, v := range c.Racks {
			if _, ok := v[*c.Namenode.Rack]; ok {
				stringBuffer.WriteString(c.Namenode.IP + " " + "/" + k + "/" + *c.Namenode.Rack + "\n")
				break
			} else {

				stringBuffer.WriteString(c.Namenode.IP + " " + "/default-rack" + "\n")
			}
		}

	}

	return stringBuffer.String(), nil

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
