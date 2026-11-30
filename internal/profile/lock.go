package profile

import (
	"fmt"
	"strings"
)

// Lock modes: empty = unlocked; lab = permissive local; prod = hard safety rails.
const (
	LockLab  = "lab"
	LockProd = "prod"
)

// ApplyLock mutates flag map for named lock. Flags that violate prod are rejected.
func ApplyLock(f map[string]string, lock string) error {
	lock = strings.ToLower(strings.TrimSpace(lock))
	switch lock {
	case "", "none", "off":
		return nil
	case LockLab:
		if f["allow-private"] == "" {
			f["allow-private"] = "true"
		}
		if f["url-scheme"] == "" {
			f["url-scheme"] = "any"
		}
		f["lock"] = LockLab
		return nil
	case LockProd:
		if f["tls-insecure"] == "true" {
			return fmt.Errorf("lock=prod forbids --tls-insecure (staging only under lock=lab)")
		}
		if f["allow-weak-secret"] == "true" {
			return fmt.Errorf("lock=prod forbids --allow-weak-secret")
		}
		if f["allow-private"] == "true" {
			return fmt.Errorf("lock=prod forbids --allow-private (RFC1918); use lock=lab for local/docker")
		}
		f["allow-private"] = "false"
		f["url-scheme"] = "https"
		f["lock"] = LockProd
		return nil
	default:
		return fmt.Errorf("unknown --lock %q (lab|prod)", lock)
	}
}

// BuiltinPreset returns an optional config-shaped profile for lab/prod docs.
func BuiltinPreset(name string) (Profile, error) {
	switch strings.ToLower(name) {
	case LockLab:
		return Profile{
			Name: "lab", Mode: "offline", Provider: "generic", Format: "json",
		}, nil
	case LockProd:
		return Profile{
			Name: "prod", Mode: "offline", Provider: "generic", Format: "json",
		}, nil
	default:
		return Profile{}, fmt.Errorf("unknown preset %q", name)
	}
}
