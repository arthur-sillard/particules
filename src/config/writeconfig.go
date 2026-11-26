package config

import (
	"encoding/json"
	"fmt"
	"os"
)

func Write(fileName string) {
	content, err := json.MarshalIndent(General, "", "  ")
	if err != nil {
		fmt.Println("Impossible d'ouvrir le fichier : ", err)
		return
	}

	err = os.WriteFile(fileName, content, 0644)
	if err != nil {
		fmt.Println("Impossible d'écrire dans le fichier : ", err)
		return
	}

}
