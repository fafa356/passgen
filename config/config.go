package config

import (
	"errors"
	"log"
	"os"
	"path/filepath"
	"strings"
)

const (
	Digital    = "1234567890"
	Characters = `!@#$%^&*|/\`
	Symbols    = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz"
)

type Mode string

const (
	ModeGen    Mode = "generate"
	ModeList   Mode = "list"
	ModeDelete Mode = "delete"
	ModeSearch Mode = "search"
	ModeSave   Mode = "save"
)

type Config struct {
	PassLength    int    `json:"pass_length"`
	UseSymbols    bool   `json:"symbols"`
	UseDigital    bool   `json:"digital"`
	UseCharacters bool   `json:"characters"`
	Reveal        bool   `json:"reveal"`
	AmountPass    int    `json:"amount_pass"`
	Label         string `json:"label"`
	Mode          Mode   `json:"mode"`
	Delete        string `json:"delete"`
	Search        string `json:"search"`
	Add           string `json:"add"`
	AddLabel      string `json:"add_label"`
}

func ValidateMode(conf Config) error {
	// Перевірка чи не пустка мітка і чи не містить заборонених символів
	if conf.Label != "" {
		if strings.ContainsAny(conf.Label, Characters) {
			return errors.New("label contains invalid characters")
		}
	}
	switch conf.Mode {
	case ModeGen:
		// Перевірка на кількість символів в паролі
		if conf.PassLength < 8 || conf.PassLength > 128 {
			return errors.New("password must be at least 8 characters")
		}
		// Перевірка чи є хоча б 1 тип символу true
		if !conf.UseSymbols && !conf.UseDigital && !conf.UseCharacters {
			return errors.New("must specify one of symbols, digital, or characters")
		}
		// Перевірка на кількість паролів
		if conf.AmountPass < 1 || conf.AmountPass > 50 {
			return errors.New("amount pass must be between 1 and 50")
		}

	case ModeDelete:
		if conf.Delete == "" {
			return errors.New("label is required for deletion")
		}
	case ModeList:
	case ModeSearch:
		if conf.Search == "" {
			return errors.New("label is required for search")
		}
	case ModeSave:
		if conf.Add == "" {
			return errors.New("password is required for save")
		}
		if conf.AddLabel == "" {
			return errors.New("label is required for add")
		}
	}
	return nil
}

func GetSaveFilePath() string {
	dirConfig, err := os.UserConfigDir()
	if err != nil {
		log.Fatal(err)
	}
	appDir := filepath.Join(dirConfig, "passgen")
	_ = os.MkdirAll(appDir, 0755)
	return filepath.Join(appDir, "passwords.json")
}
