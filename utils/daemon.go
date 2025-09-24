package utils

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
)

// MockConfig represents the Docker daemon configuration
type MockConfig struct {
	RegistryMirrors []string `json:"registry-mirrors"`
}

// LoadMockConfig loads the mock configuration from a file
func LoadMockConfig(filename string) (*MockConfig, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, fmt.Errorf("读取Mock配置文件失败: %v", err)
	}

	var config MockConfig
	err = json.Unmarshal(data, &config)
	if err != nil {
		return nil, fmt.Errorf("解析JSON失败: %v", err)
	}

	return &config, nil
}

// SaveMockConfig saves the mock configuration to a file
func SaveMockConfig(filename string, config *MockConfig) error {
	data, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		return fmt.Errorf("生成JSON失败: %v", err)
	}

	err = os.WriteFile(filename, data, 0644)
	if err != nil {
		return fmt.Errorf("写入Mock配置文件失败: %v", err)
	}

	return nil
}

// GetMockConfigPreview gets a formatted preview of the mock configuration
func GetMockConfigPreview(filename string) (string, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return "", fmt.Errorf("读取Mock配置文件失败: %v", err)
	}

	var config MockConfig
	err = json.Unmarshal(data, &config)
	if err != nil {
		return string(data), nil
	}

	formattedData, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		return string(data), nil
	}

	return string(formattedData), nil
}

// AddRegistryMirror adds a registry mirror to the configuration
func AddRegistryMirror(filename string, mirror string) error {
	config, err := LoadMockConfig(filename)
	if err != nil {
		return err
	}

	for _, existingMirror := range config.RegistryMirrors {
		if existingMirror == mirror {
			return fmt.Errorf("镜像源已存在: %s", mirror)
		}
	}

	config.RegistryMirrors = append(config.RegistryMirrors, mirror)
	return SaveMockConfig(filename, config)
}

// RemoveRegistryMirror removes a registry mirror from the configuration
func RemoveRegistryMirror(filename string, mirror string) error {
	config, err := LoadMockConfig(filename)
	if err != nil {
		return err
	}

	var updatedMirrors []string
	for _, existingMirror := range config.RegistryMirrors {
		if existingMirror != mirror {
			updatedMirrors = append(updatedMirrors, existingMirror)
		}
	}

	config.RegistryMirrors = updatedMirrors
	return SaveMockConfig(filename, config)
}

// UpdateRegistryMirrors updates all registry mirrors in the configuration
func UpdateRegistryMirrors(filename string, mirrors []string) error {
	config := &MockConfig{RegistryMirrors: mirrors}
	return SaveMockConfig(filename, config)
}

// CreateDefaultMockConfig creates a default mock configuration file
func CreateDefaultMockConfig(filename string) error {
	config := &MockConfig{
		RegistryMirrors: []string{},
	}
	return SaveMockConfig(filename, config)
}

// GetDockerDaemonConfigPath returns the path to the Docker daemon configuration file
func GetDockerDaemonConfigPath() string {
	switch runtime.GOOS {
	case "windows":
		// Windows: %ProgramData%\Docker\config\daemon.json
		return filepath.Join(os.Getenv("ProgramData"), "Docker", "config", "daemon.json")
	case "darwin":
		// macOS: ~/.docker/daemon.json
		home, err := os.UserHomeDir()
		if err != nil {
			return ""
		}
		return filepath.Join(home, ".docker", "daemon.json")
	case "linux":
		// Linux: /etc/docker/daemon.json
		return "/etc/docker/daemon.json"
	default:
		return ""
	}
}
