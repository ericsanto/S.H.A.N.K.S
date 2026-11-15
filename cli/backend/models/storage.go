package models

type Storage struct {
	Type     string   `yaml:"type"`
	Machines []string `yaml:"machines"`
}
