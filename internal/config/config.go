package config

import (
	"log"
	"os"
	"path/filepath"

	"github.com/spf13/viper"

	"github.com/nickheyer/discoshot/internal/hotkey"
)

// Init sets up Viper with defaults and reads the config file.
func Init() {
	homeDir, _ := os.UserHomeDir()

	viper.SetDefault("save_dir", filepath.Join(homeDir, "Pictures", "discoshot"))
	viper.SetDefault("format", "png")
	viper.SetDefault("jpeg_quality", 90)
	viper.SetDefault("record_format", "mp4")
	viper.SetDefault("record_fps", 30)
	viper.SetDefault("show_preview", true)
	viper.SetDefault("copy_after_save", false)

	configDir := os.Getenv("XDG_CONFIG_HOME")
	if configDir == "" {
		configDir = filepath.Join(homeDir, ".config")
	}

	viper.SetConfigName("config")
	viper.SetConfigType("toml")
	viper.AddConfigPath(filepath.Join(configDir, "discoshot"))

	if err := viper.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			log.Printf("config: read error: %v", err)
		}
	}
}

// Save writes the current config to disk.
func Save() error {
	configDir := os.Getenv("XDG_CONFIG_HOME")
	if configDir == "" {
		homeDir, _ := os.UserHomeDir()
		configDir = filepath.Join(homeDir, ".config")
	}
	dir := filepath.Join(configDir, "discoshot")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}

	path := filepath.Join(dir, "config.toml")
	return viper.WriteConfigAs(path)
}

// Convenience getters

func SaveDir() string       { return viper.GetString("save_dir") }
func Format() string        { return viper.GetString("format") }
func JPEGQuality() int      { return viper.GetInt("jpeg_quality") }
func RecordFormat() string  { return viper.GetString("record_format") }
func RecordFPS() int        { return viper.GetInt("record_fps") }
func ShowPreview() bool     { return viper.GetBool("show_preview") }
func CopyAfterSave() bool   { return viper.GetBool("copy_after_save") }

// Convenience setters

func SetSaveDir(v string)       { viper.Set("save_dir", v) }
func SetFormat(v string)        { viper.Set("format", v) }
func SetJPEGQuality(v int)      { viper.Set("jpeg_quality", v) }
func SetRecordFormat(v string)  { viper.Set("record_format", v) }
func SetRecordFPS(v int)        { viper.Set("record_fps", v) }
func SetShowPreview(v bool)     { viper.Set("show_preview", v) }
func SetCopyAfterSave(v bool)   { viper.Set("copy_after_save", v) }

// Hotkeys returns the configured hotkey bindings.
// Viper doesn't handle complex structs well, so hotkeys use defaults for now.
func Hotkeys() []hotkey.Binding {
	return hotkey.DefaultBindings()
}
