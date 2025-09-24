package utils

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"gopkg.in/yaml.v2"
)

type Mirror struct {
	Name    string `yaml:"name"`
	URL     string `yaml:"url"`
	Country string `yaml:"country"`
}

type MirrorConfig struct {
	Mirrors []Mirror `yaml:"mirrors"`
}

func LoadMirrors(filename string) ([]Mirror, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, fmt.Errorf("读取文件失败: %v", err)
	}

	var config MirrorConfig
	err = yaml.Unmarshal(data, &config)
	if err != nil {
		return nil, fmt.Errorf("解析YAML失败: %v", err)
	}

	return config.Mirrors, nil
}

func SaveMirrors(filename string, mirrors []Mirror) error {
	config := MirrorConfig{Mirrors: mirrors}
	data, err := yaml.Marshal(config)
	if err != nil {
		return fmt.Errorf("生成YAML失败: %v", err)
	}

	err = os.WriteFile(filename, data, 0644)
	if err != nil {
		return fmt.Errorf("写入文件失败: %v", err)
	}

	return nil
}

func GetMirrorsPreview(filename string) (string, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return "", fmt.Errorf("读取文件失败: %v", err)
	}

	return string(data), nil
}

func AddMirror(filename string, mirror Mirror) error {
	mirrors, err := LoadMirrors(filename)
	if err != nil {
		return err
	}

	mirrors = append(mirrors, mirror)
	return SaveMirrors(filename, mirrors)
}

func RemoveMirror(filename string, mirrorName string) error {
	mirrors, err := LoadMirrors(filename)
	if err != nil {
		return err
	}

	var updatedMirrors []Mirror
	for _, mirror := range mirrors {
		if mirror.Name != mirrorName {
			updatedMirrors = append(updatedMirrors, mirror)
		}
	}

	return SaveMirrors(filename, updatedMirrors)
}

func UpdateMirror(filename string, oldName string, newMirror Mirror) error {
	mirrors, err := LoadMirrors(filename)
	if err != nil {
		return err
	}

	for i, mirror := range mirrors {
		if mirror.Name == oldName {
			mirrors[i] = newMirror
			break
		}
	}

	return SaveMirrors(filename, mirrors)
}

type MirrorWithRTT struct {
	Mirror Mirror
	RTT    string
}

func testMirrorRTT(url string) string {
	if !strings.HasPrefix(url, "http://") && !strings.HasPrefix(url, "https://") {
		return "N/A"
	}

	client := &http.Client{
		Timeout: 3 * time.Second,
	}

	start := time.Now()
	resp, err := client.Get(url)
	if err != nil {
		return "Timeout"
	}
	defer func(Body io.ReadCloser) {
		err := Body.Close()
		if err != nil {
			fmt.Println("Error closing response body:", err)
		}
	}(resp.Body)

	duration := time.Since(start)
	return fmt.Sprintf("%.0fms", duration.Seconds()*1000)
}

func TestMirrorsRTT(mirrors []Mirror) []MirrorWithRTT {
	var wg sync.WaitGroup
	results := make([]MirrorWithRTT, len(mirrors))
	resultChan := make(chan MirrorWithRTT, len(mirrors))

	for i, mirror := range mirrors {
		wg.Add(1)
		go func(idx int, m Mirror) {
			defer wg.Done()
			rtt := testMirrorRTT(m.URL)
			resultChan <- MirrorWithRTT{
				Mirror: m,
				RTT:    rtt,
			}
		}(i, mirror)
	}

	go func() {
		wg.Wait()
		close(resultChan)
	}()

	i := 0
	for result := range resultChan {
		results[i] = result
		i++
	}

	return results
}

func SortMirrorsByRTT(mirrorsWithRTT []MirrorWithRTT) []MirrorWithRTT {
	var validMirrors, timeoutMirrors []MirrorWithRTT

	for _, mirror := range mirrorsWithRTT {
		if mirror.RTT == "Timeout" || mirror.RTT == "N/A" {
			timeoutMirrors = append(timeoutMirrors, mirror)
		} else {
			validMirrors = append(validMirrors, mirror)
		}
	}

	n := len(validMirrors)
	for i := 0; i < n-1; i++ {
		for j := i + 1; j < n; j++ {
			var val1, val2 float64
			fmt.Sscanf(validMirrors[i].RTT, "%fms", &val1)
			fmt.Sscanf(validMirrors[j].RTT, "%fms", &val2)

			if val1 > val2 {
				validMirrors[i], validMirrors[j] = validMirrors[j], validMirrors[i]
			}
		}
	}

	return append(validMirrors, timeoutMirrors...)
}
