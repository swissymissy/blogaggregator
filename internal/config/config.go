package config

import (
	"os"
	"encoding/json"
	"fmt"
)

type Config struct{
	DBURL 			string 	`json:"db_url"`
	CurrentUsername string 	`json:"current_user_name"`
}

const configFilename = ".gatorconfig.json"

func getConfigFilePath() (string, error) {
	// get home directory 
	homePath, err := os.UserHomeDir() 
	if err != nil {
		return "", fmt.Errorf("error finding home path: %w",err)
	}

	filePath := homePath + "/" + configFilename

	return filePath, nil
}

func Read() (Config, error) {

	filePath , err := getConfigFilePath()
	if err != nil {
		return Config{}, fmt.Errorf("error getting home path: %w", err)
	}

	// read file
	data, err := os.ReadFile(filePath)
	if err != nil {
		return Config{}, fmt.Errorf("error ReadFile: %w", err)
	}

	// decoding json bytes
	var cfg Config
	err = json.Unmarshal(data, &cfg)
	if err != nil {
		return Config{}, fmt.Errorf("error decoding json bytes: %w", err)
	}

	return cfg, nil

}

// helper function
func writeToConfigFile(data []byte) error {
	
	filePath, err := getConfigFilePath()
	if err != nil {
		return fmt.Errorf("error getting file path: %w", err)
	}

	// file permission: 0644 means read/write for the owner. read-only for others
	perm := os.FileMode(0644)

	err = os.WriteFile(filePath, data, perm )
	if err != nil {
		fmt.Errorf("error writing config file: %w", err)
	}
	
	return nil 
}

// update username
func (c *Config) SetUser(newUsername string) (error) {
	c.CurrentUsername = newUsername

	// convert struct to json bytes
	data, err := json.Marshal(c)
	if err != nil {
		return fmt.Errorf("error converting struct to json bytes: %w", err)
	}

	// write to config file
	err = writeToConfigFile(data)

	return nil
}