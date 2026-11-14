package config

import (
	"os"
	"path"

	"go.yaml.in/yaml/v3"
)

type Config struct {
	InstallDir string   `yaml:"install_dir"`
	Mirror     []string `yaml:"mirror"`
}

func DefaultConfig() *Config {
	h, err := os.UserHomeDir()
	if err != nil {
		panic(err)
	}
	return &Config{
		InstallDir: path.Join(h, ".gvp"),
		Mirror: []string{
			"https://mirrors.hust.edu.cn/golang/",
			"https://mirror.nju.edu.cn/golang/",
			"https://mirrors.qlu.edu.cn/golang/",
		},
	}
}
func (conf *Config) ReadFile(fp string) {
	data, err := os.ReadFile(fp)
	if err != nil {
		panic(err)
	}
	err = yaml.Unmarshal(data, conf)
	if err != nil {
		panic(err)
	}
}

func (conf *Config) SaveFile(fp string) {
	data, err := yaml.Marshal(conf)
	if err != nil {
		panic(err)
	}
	err = os.WriteFile(fp, data, 0644)
}
