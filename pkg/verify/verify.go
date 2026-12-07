package verify

import (
	"fmt"
	"os"

	"net/url"

	types "github.com/cncf/presentations/pkg/types"
	"gopkg.in/yaml.v3"
)

// validateURL checks that a URL is absolute and uses http or https.
// Verification must not depend on remote availability: historical entries
// remain valid data even when a third-party host stops serving them.
func validateURL(raw string) error {
	u, err := url.Parse(raw)
	if err != nil {
		return err
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return fmt.Errorf("unsupported URL scheme %q", u.Scheme)
	}
	if u.Host == "" {
		return fmt.Errorf("URL has no host")
	}
	return nil
}

func Verify(f string) error {
	yamlFile, err := os.ReadFile(f)
	if err != nil {
		return fmt.Errorf("yamlFile.Get err   #%v ", err)
	}

	data := types.Presentations{}
	err = yaml.Unmarshal(yamlFile, &data)
	if err != nil {
		return fmt.Errorf("unmarshal error: %v", err)
	}

	errors := []error{}
	for key, entry := range data {
		if entry.Name == "" {
			errors = append(errors, fmt.Errorf("empty name detected for entry %d", key))
			continue
		}

		if entry.Description == "" {
			errors = append(errors, fmt.Errorf("empty description detected for '%s'", entry.Name))
		}
		if entry.Date.IsZero() {
			errors = append(errors, fmt.Errorf("empty date detected for entry '%s'", entry.Name))
		}

		if entry.Slides != "" {
			if err := validateURL(entry.Slides); err != nil {
				errors = append(errors, fmt.Errorf("invalid slides URL for %s: %v", entry.Name, err))
			}
		} else {
			errors = append(errors, fmt.Errorf("slides URL empty for %s", entry.Name))
		}

		if entry.Video != "" {
			if err := validateURL(entry.Video); err != nil {
				errors = append(errors, fmt.Errorf("invalid video URL for %s: %v", entry.Name, err))
			}
		}

		for _, repo := range entry.Repos {
			if err := validateURL(repo); err != nil {
				errors = append(errors, fmt.Errorf("invalid repo URL %s: %v", repo, err))
			}
		}
	}
	if len(errors) > 0 {
		for _, err := range errors {
			fmt.Println(err)
		}
		return fmt.Errorf("errors found: %d", len(errors))
	}

	return nil
}
