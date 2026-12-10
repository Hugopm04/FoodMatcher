package recetario

import (
	"encoding/xml"
	"io"
)

func LeerRecetas(origen io.Reader) (map[string]Receta, error) {
	recetas := make(map[string]Receta)
	decodificador := xml.NewDecoder(origen)
	for {
		token, err := decodificador.Token()
		if err == io.EOF {
			return recetas, nil
		}
		if err != nil {
			return nil, err
		}
		// Extraer Receta
	}
	return recetas, nil
}
