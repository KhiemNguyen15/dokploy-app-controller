package config

import (
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"
)

type Config struct {
	DiscordBotToken       string
	DiscordApplicationID  string
	DiscordGuildID        string
	DiscordAllowedUserIDs map[string]struct{}
	DokployBaseURL        string
	DokployAPIKey         string
	DokployApplicationID  string
}

func Load() (Config, error) {
	var cfg Config
	var err error

	if cfg.DiscordBotToken, err = required("DISCORD_BOT_TOKEN"); err != nil {
		return cfg, err
	}
	if cfg.DiscordApplicationID, err = requiredID("DISCORD_APPLICATION_ID"); err != nil {
		return cfg, err
	}
	if cfg.DiscordGuildID, err = requiredID("DISCORD_GUILD_ID"); err != nil {
		return cfg, err
	}
	if cfg.DiscordAllowedUserIDs, err = allowedIDs(os.Getenv("DISCORD_ALLOWED_USER_IDS")); err != nil {
		return cfg, err
	}
	if cfg.DokployBaseURL, err = dokployURL(); err != nil {
		return cfg, err
	}
	if cfg.DokployAPIKey, err = required("DOKPLOY_API_KEY"); err != nil {
		return cfg, err
	}
	if cfg.DokployApplicationID, err = required("DOKPLOY_APPLICATION_ID"); err != nil {
		return cfg, err
	}
	return cfg, nil
}

func required(name string) (string, error) {
	value := strings.TrimSpace(os.Getenv(name))
	if value == "" {
		return "", fmt.Errorf("%s is required", name)
	}
	return value, nil
}

func requiredID(name string) (string, error) {
	value, err := required(name)
	if err != nil {
		return "", err
	}
	if !isDiscordID(value) {
		return "", fmt.Errorf("%s must be a numeric Discord ID", name)
	}
	return value, nil
}

func allowedIDs(raw string) (map[string]struct{}, error) {
	ids := make(map[string]struct{})
	for _, value := range strings.Split(raw, ",") {
		id := strings.TrimSpace(value)
		if id == "" {
			continue
		}
		if !isDiscordID(id) {
			return nil, fmt.Errorf("DISCORD_ALLOWED_USER_IDS contains an invalid Discord ID: %q", id)
		}
		ids[id] = struct{}{}
	}
	if len(ids) == 0 {
		return nil, fmt.Errorf("DISCORD_ALLOWED_USER_IDS must contain at least one Discord user ID")
	}
	return ids, nil
}

func isDiscordID(value string) bool {
	if value == "" {
		return false
	}
	id, err := strconv.ParseUint(value, 10, 64)
	return err == nil && id != 0
}

func dokployURL() (string, error) {
	value, err := required("DOKPLOY_BASE_URL")
	if err != nil {
		return "", err
	}
	u, err := url.Parse(value)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" {
		return "", fmt.Errorf("DOKPLOY_BASE_URL must be an http(s) URL without credentials, query, or fragment")
	}
	return strings.TrimRight(value, "/"), nil
}
