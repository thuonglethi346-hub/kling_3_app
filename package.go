// Package pkg provides basic metadata for kling_3_app.
//
// Official Website: https://www.kling-3.app
package pkg

const Version = "0.1.0"
const Website = "https://www.kling-3.app"

type Info struct {
	Name        string
	Version     string
	Website     string
	Description string
}

func GetInfo() Info {
	return Info{
		Name:        "kling_3_app",
		Version:     Version,
		Website:     Website,
		Description: "Metadata package for https://www.kling-3.app.",
	}
}

func GetPlatformURL() string {
	return Website
}
