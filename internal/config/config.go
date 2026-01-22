package config

import (
	"os"
	"fmt"
	"encoding/json"
)

const configFileName = ".gatorconfig.json"

type Config struct {
	DbURL           string `json:"db_url"`
	CurrentUserName string `json:"current_user_name"`
}

func getConfigFilePath() (string, error){
	home, err := os.UserHomeDir()
	if err != nil{
                fmt.Printf("$HOME not defined.\n")
	}
	return home + "/" +configFileName, nil
}
	


func write(cfg Config) error{
	file, err:= getConfigFilePath()
	if err!=nil{
		return err
	}

	data, err := json.Marshal(cfg)
	if err != nil{
		fmt.Printf("can’t marshal %s into json\n", file)
		return err
	}

	err = os.WriteFile(file, data, 0644)
	if err != nil {
		fmt.Printf("can t write the dat in %s\n", file)
		return err
	}
	return nil
}

func Read()  (Config, error){

	file, err:= getConfigFilePath()
	if err!=nil{
		var cfg Config
		return cfg, err
	}
	configData, err := os.ReadFile(file)
	if err != nil{
		fmt.Printf("%s: Can’t open the config file.\n", file)
	}
	var cfg Config
	if err=json.Unmarshal(configData, &cfg); err != nil{
		fmt.Println("can’t unmarshal the json file")		
		return cfg, err
	}

	return cfg, nil
}

func (c Config) SetUser(name string) error{
	c.CurrentUserName = name
	err := write(c)
	return err
}

