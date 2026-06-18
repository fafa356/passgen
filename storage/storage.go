package storage

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"text/tabwriter"
	"time"
)

type PasswordEntry struct {
	Label    string    `json:"label"`
	Password string    `json:"password"`
	Time     time.Time `json:"time"`
	Strength string    `json:"strength"`
}

func ReadFile(filePath string) ([]PasswordEntry, error) {
	var entries []PasswordEntry
	file, err := os.ReadFile(filePath)
	if err != nil {
		if os.IsNotExist(err) {
			return entries, nil
		}
		return entries, err
	}
	err = json.Unmarshal(file, &entries)
	if err != nil {
		return entries, err
	}
	return entries, nil
}

func SavePassword(filePath string, entry PasswordEntry) error {
	passwords, err := ReadFile(filePath)
	if err != nil {
		return err
	}
	for _, password := range passwords {
		if entry.Label == password.Label {
			return errors.New("password entry already exists")
		}
	}
	passwords = append(passwords, entry)
	pass, err := json.Marshal(&passwords)
	if err != nil {
		return err
	}
	return os.WriteFile(filePath, pass, 0644)

}

func DeletePassword(filePath string, label string) error {
	passwords, err := ReadFile(filePath)
	if err != nil {
		return err
	}
	foundIndex := -1
	for i, password := range passwords {
		if password.Label == label {
			foundIndex = i
			break
		}

	}
	if foundIndex == -1 {
		return errors.New("password entry doesn't exist")
	}

	passwords = append(passwords[:foundIndex], passwords[foundIndex+1:]...)

	pass, err := json.Marshal(&passwords)
	if err != nil {
		return err
	}
	return os.WriteFile(filePath, pass, 0644)
}

func ListPasswords(filePath string, reveal bool) error {
	passwords, err := ReadFile(filePath)
	if err != nil {
		return err
	}
	if len(passwords) == 0 {
		return errors.New("no passwords found")
	}
	w := tabwriter.NewWriter(os.Stdout, 0, 8, 2, ' ', 0)
	fmt.Fprintln(w, "Мітка\tPassword\tДата\tМіцність")

	for _, password := range passwords {
		displayPassword := password.Password
		if !reveal {
			displayPassword = "*********"
		}
		fmt.Fprintf(w, "%s\t%s\t%s\t%s\n", password.Label, displayPassword, password.Time.Format("2006-01-02 15:04"), password.Strength)
	}
	w.Flush()
	return nil
}

func SearchPasswords(filePath string, label string, reveal bool) error {
	passwords, err := ReadFile(filePath)
	if err != nil {
		return err
	}
	if len(passwords) == 0 {
		return errors.New("no passwords found")
	}
	w := tabwriter.NewWriter(os.Stdout, 0, 8, 2, ' ', 0)
	fmt.Fprintln(w, "Мітка\tPassword\tДата\tМіцність")

	for _, password := range passwords {
		displayPassword := password.Password
		if !reveal {
			displayPassword = "*********"
		}
		if password.Label != label {
			return errors.New("password entry doesn't exist")
		}
		fmt.Fprintf(w, "%s\t%s\t%s\t%s\n", password.Label, displayPassword, password.Time.Format("2006-01-02 15:04"), password.Strength)
	}

	w.Flush()
	return nil
}
