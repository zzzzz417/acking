package configx

import (
	"errors"
	"fmt"
	"os"

	"github.com/caarlos0/env/v11"
	"github.com/go-playground/validator/v10"
	"github.com/joho/godotenv"
)

// Load reads an optional .env file, then parses the process environment.
// Existing process variables take precedence over values from the file.
func Load(c any, envFile string) error {
	if err := godotenv.Load(envFile); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("loading .env file: %w", err)
	}
	if err := env.Parse(c); err != nil {
		return fmt.Errorf("parsing configx: %w", err)
	}
	if err := validating(c); err != nil {
		return fmt.Errorf("validating: %w", err)
	}
	return nil
}

// validate is a package-level singleton. validator.New() initializes
// internal caches and is expensive to create, so it is reused globally.
// Validation methods are safe for concurrent use.
var validate = validator.New()

// validating enforces the `validate` struct tags on c via the
// go-playground/validator library.
//
// env.Parse only reads environment variables and performs presence checks
// (`,required`, `,notEmpty`); it does not validate field contents. Rules
// such as length, format, and enum membership are handled here.
//
// Struct tags are declared like:
//
//	type Config struct {
//	    Port int `validate:"required,gte=1,lte=65535"`
//	}
//
// The returned error is validator.ValidationErrors for field-level
// failures; callers can unwrap it with errors.As.
func validating(c any) error {
	if err := validate.Struct(c); err != nil {
		return err
	}
	return nil
}
