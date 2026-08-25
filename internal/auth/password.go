package auth

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"golang.org/x/crypto/argon2"
)

const (
	argonMemory  uint32 = 64 * 1024
	argonTime    uint32 = 1
	argonThreads uint8  = 4
	argonKeyLen  uint32 = 32
	argonSaltLen        = 16
)

func HashPassword(password string) (string, error) {
	salt := make([]byte, argonSaltLen)
	if _, err := rand.Read(salt); err != nil {
		return "", fmt.Errorf("generate password salt: %w", err)
	}

	hash := argon2.IDKey([]byte(password), salt, argonTime, argonMemory, argonThreads, argonKeyLen)
	encodedSalt := base64.RawStdEncoding.EncodeToString(salt)
	encodedHash := base64.RawStdEncoding.EncodeToString(hash)
	return fmt.Sprintf("$argon2id$v=19$m=%d,t=%d,p=%d$%s$%s", argonMemory, argonTime, argonThreads, encodedSalt, encodedHash), nil
}

func ComparePassword(encodedHash, password string) bool {
	parameters, salt, expectedHash, err := parsePasswordHash(encodedHash)
	if err != nil {
		return false
	}

	actualHash := argon2.IDKey([]byte(password), salt, parameters.time, parameters.memory, parameters.threads, uint32(len(expectedHash)))
	return subtle.ConstantTimeCompare(actualHash, expectedHash) == 1
}

type argonParameters struct {
	memory  uint32
	time    uint32
	threads uint8
}

func parsePasswordHash(encodedHash string) (argonParameters, []byte, []byte, error) {
	parts := strings.Split(encodedHash, "$")
	if len(parts) != 6 || parts[1] != "argon2id" || parts[2] != "v=19" {
		return argonParameters{}, nil, nil, errors.New("invalid argon2id password hash")
	}

	parameters := argonParameters{}
	for _, parameter := range strings.Split(parts[3], ",") {
		keyValue := strings.SplitN(parameter, "=", 2)
		if len(keyValue) != 2 {
			return argonParameters{}, nil, nil, errors.New("invalid argon2id parameters")
		}
		value, err := strconv.ParseUint(keyValue[1], 10, 32)
		if err != nil {
			return argonParameters{}, nil, nil, errors.New("invalid argon2id parameter value")
		}
		switch keyValue[0] {
		case "m":
			parameters.memory = uint32(value)
		case "t":
			parameters.time = uint32(value)
		case "p":
			if value > 255 {
				return argonParameters{}, nil, nil, errors.New("invalid argon2id thread count")
			}
			parameters.threads = uint8(value)
		default:
			return argonParameters{}, nil, nil, errors.New("unknown argon2id parameter")
		}
	}
	if parameters.memory == 0 || parameters.time == 0 || parameters.threads == 0 {
		return argonParameters{}, nil, nil, errors.New("incomplete argon2id parameters")
	}

	salt, err := base64.RawStdEncoding.DecodeString(parts[4])
	if err != nil || len(salt) < 8 {
		return argonParameters{}, nil, nil, errors.New("invalid argon2id salt")
	}
	hash, err := base64.RawStdEncoding.DecodeString(parts[5])
	if err != nil || len(hash) == 0 {
		return argonParameters{}, nil, nil, errors.New("invalid argon2id hash")
	}
	return parameters, salt, hash, nil
}
