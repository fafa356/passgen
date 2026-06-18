package generator

import (
	"crypto/rand"
	"errors"
	"math/big"
	"passgen/config"
	"strings"
)

type GenConfig struct {
	PassLength   int  `json:"pass_length"`
	UseSymbols   bool `json:"use_symbols"`
	UseDigital   bool `json:"use_digital"`
	UseCharacter bool `json:"use_character"`
	AmountPass   int  `json:"amount_pass"`
}

func Generator(genConfig GenConfig) ([]string, error) {
	// створення набору символів
	var builder strings.Builder

	if genConfig.UseCharacter {
		builder.WriteString(config.Characters)
	}
	if genConfig.UseDigital {
		builder.WriteString(config.Digital)
	}
	if genConfig.UseSymbols {
		builder.WriteString(config.Symbols)
	}
	charset := builder.String()
	// перевірка чи не пустий набір символів
	if charset == "" {
		return nil, errors.New("charset cannot be empty")
	}

	result := make([]string, genConfig.AmountPass)

	maxi := big.NewInt(int64(len(charset)))

	for i := range result {
		var builder strings.Builder
		for range genConfig.PassLength {
			index, err := rand.Int(rand.Reader, maxi)
			if err != nil {
				return nil, err
			}
			sym := charset[index.Int64()]
			builder.WriteByte(sym)
		}
		var char2 []string
		if genConfig.UseCharacter && !strings.ContainsAny(builder.String(), config.Characters) {
			char2 = append(char2, config.Characters)
		}
		if genConfig.UseSymbols && !strings.ContainsAny(builder.String(), config.Symbols) {
			char2 = append(char2, config.Symbols)
		}
		if genConfig.UseDigital && !strings.ContainsAny(builder.String(), config.Digital) {
			char2 = append(char2, config.Digital)
		}

		if len(char2) > 0 {
			result[i], _ = ReplaceSymbol(builder.String(), char2)
			builder.Reset()

		} else {
			result[i] = builder.String()
			builder.Reset()
		}

	}
	return result, nil
}

func ReplaceSymbol(pass string, char []string) (string, error) {
	passBytes := []byte(pass)
	pos := make(map[int]bool)
	maxi := big.NewInt(int64(len(passBytes)))

	for _, charset := range char {
		var foundPos int
		maxCharset := big.NewInt(int64(len(charset)))
		indexChar, err := rand.Int(rand.Reader, maxCharset)
		if err != nil {
			return "", err
		}
		for {
			index, err := rand.Int(rand.Reader, maxi)
			if err != nil {
				return "", err
			}
			if !pos[int(index.Int64())] {
				foundPos = int(index.Int64())
				pos[int(index.Int64())] = true
				break
			}

		}

		passBytes[foundPos] = charset[indexChar.Int64()]
	}
	return string(passBytes), nil
}
func EvaluatePassword(password string) string {
	score := 0
	types := 0
	lenPassword := len(password)
	switch {
	case lenPassword < 8:
		score += 0
	case lenPassword >= 8 && lenPassword <= 11:
		score += 10
	case lenPassword >= 12 && lenPassword <= 15:
		score += 20
	case lenPassword >= 16 && lenPassword <= 19:
		score += 30
	case lenPassword >= 20:
		score += 40
	}
	if strings.ContainsAny(password, config.Characters) {
		score += 15
		types += 1
	}
	if strings.ContainsAny(password, config.Digital) {
		score += 15
		types += 1
	}
	if strings.ContainsAny(password, config.Symbols) {
		score += 15
		types += 1
	}
	if types == 3 && lenPassword >= 20 {
		score += 10
	}
	switch {
	case score >= 0 && score <= 30:
		return "Слабкий"
	case score >= 31 && score <= 60:
		return "Середній"
	case score >= 61 && score <= 80:
		return "Сильний"
	case score >= 81 && score <= 95:
		return "Відмінний"
	default:
		return "Невідомо"
	}

}
