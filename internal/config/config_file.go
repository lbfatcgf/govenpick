package config

import (
	"os"
	"path"
)

func ConfigPath(path_form_arg *string) string {
	if path_form_arg != nil && *path_form_arg != "" {
		return *path_form_arg
	}
	cfp := os.Getenv("GVP_CONFIG")
	if cfp != "" {
		return cfp
	}
	ucd, err := os.UserConfigDir()
	if err != nil {
		panic(err)
	}
	return path.Join(ucd, "gvp", "config.yaml")
}

func ConfigFileIsExt(cpf string) bool {
	_, err := os.Stat(cpf)
	if err != nil {
		if os.IsNotExist(err) {
			return false
		}
		panic(err)
	}

	return true
}
