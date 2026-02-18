package pathfinder

import (
	"reflect"
	"testing"
)

func TestCreatePayloads(t *testing.T) {
	type args struct {
		URL string
	}
	tests := []struct {
		name string
		args args
		want []string
	}{
		{"Base URL", args{"https://www.example.com/"},
			[]string{
				"https://www.example.com/../",
				"https://www.example.com/%2e%2e%2f",
				"https://www.example.com/..%2f",
				"https://www.example.com/;../",
				"https://www.example.com////",
			}},
		{"Directories", args{"https://www.example.com/api/v1/"},
			[]string{
				"https://www.example.com/api/v1/../../",
				"https://www.example.com/api/v1/%2e%2e%2f%2e%2e%2f",
				"https://www.example.com/api/v1/..%2f..%2f",
				"https://www.example.com/api/v1/;../../",
				"https://www.example.com/api/v1/////../",
			}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := CreatePayloads(tt.args.URL)
			var urls []string
			for _, payload := range got {
				urls = append(urls, payload.URL)
			}
			if !reflect.DeepEqual(urls, tt.want) {
				t.Errorf("CreatePayloads() = %v, want %v", urls, tt.want)
			}
		})
	}
}
