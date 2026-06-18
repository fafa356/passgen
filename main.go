package main

import (
	"flag"
	"fmt"
	"log"
	"passgen/config"
	"passgen/generator"
	"passgen/storage"
	"time"
)

func main() {
	length := flag.Int("length", 8, "Password length")
	symbols := flag.Bool("symbols", false, "Include special symbols (!@#$%^&*)")
	characters := flag.Bool("characters", false, "Include letters (a-z, A-Z)")
	digits := flag.Bool("digits", false, "Include digits (0-9)")
	save := flag.String("save", "", "Save generated password with a label (e.g. -save github)")
	amount := flag.Int("amount", 1, "Number of passwords to generate")
	list := flag.Bool("list", false, "List all saved passwords")
	reveal := flag.Bool("reveal", false, "Show real passwords instead of *** (use with -list or -search)")
	del := flag.String("delete", "", "Delete a saved password by label (e.g. -delete github)")
	search := flag.String("search", "", "Search a saved password by label (e.g. -search github)")
	add := flag.String("add", "", "Save a custom password (use with -label)")
	label := flag.String("label", "", "Label for a custom password (use with -add)")
	flag.Parse()

	filepath := config.GetSaveFilePath()

	var mode config.Mode
	if *list {
		mode = config.ModeList
	} else if *del != "" {
		mode = config.ModeDelete
	} else if *search != "" {
		mode = config.ModeSearch
	} else if *add != "" {
		mode = config.ModeSave
	} else {
		mode = config.ModeGen
	}

	conf := config.Config{
		PassLength:    *length,
		UseSymbols:    *symbols,
		UseDigital:    *digits,
		UseCharacters: *characters,
		Reveal:        *reveal,
		AmountPass:    *amount,
		Label:         *save,
		Mode:          mode,
		Delete:        *del,
		Search:        *search,
		Add:           *add,
		AddLabel:      *label,
	}
	err := config.ValidateMode(conf)
	if err != nil {
		log.Fatal(err)
	}

	switch conf.Mode {
	case config.ModeGen:
		getConfig := generator.GenConfig{
			PassLength:   conf.PassLength,
			UseSymbols:   conf.UseSymbols,
			UseDigital:   conf.UseDigital,
			UseCharacter: conf.UseCharacters,
			AmountPass:   conf.AmountPass,
		}
		passwords, err := generator.Generator(getConfig)
		if err != nil {
			log.Fatal(err)
		}

		var strengthToSave string
		for i, pass := range passwords {
			strength := generator.EvaluatePassword(pass)
			fmt.Printf("%d: %s — %s \n", i+1, pass, strength)
			if i == 0 {
				strengthToSave = strength
			}
		}

		passwordEntry := storage.PasswordEntry{
			Label:    conf.Label,
			Password: passwords[0],
			Time:     time.Now(),
			Strength: strengthToSave,
		}
		if len(conf.Label) != 0 {
			err := storage.SavePassword(filepath, passwordEntry)
			if err != nil {
				log.Fatal(err)
			}
		}
	case config.ModeList:
		err := storage.ListPasswords(filepath, conf.Reveal)
		if err != nil {
			log.Fatal(err)
		}
	case config.ModeSearch:
		err := storage.SearchPasswords(filepath, conf.Search, conf.Reveal)
		if err != nil {
			log.Fatal(err)
		}
	case config.ModeDelete:
		err := storage.DeletePassword(filepath, conf.Delete)
		if err != nil {
			log.Fatal(err)
		}
	case config.ModeSave:
		strength := generator.EvaluatePassword(conf.Add)
		passwordEntry := storage.PasswordEntry{
			Label:    conf.AddLabel,
			Password: conf.Add,
			Time:     time.Now(),
			Strength: strength,
		}
		err := storage.SavePassword(filepath, passwordEntry)
		if err != nil {
			log.Fatal(err)
		}
	}
}
