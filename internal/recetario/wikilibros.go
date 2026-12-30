package recetario

/*

import (
	"encoding/xml"
	"io"
)

func LeerRecetas(origen io.Reader) (map[string]Receta, error) {
	recetas := make(map[string]Receta)
	decodificador := xml.NewDecoder(origen)
	for {
		//token, err := LeerToken(origen, *decodificador)
		err = nil
		if err == io.EOF {
			return recetas, nil
		} else if err != nil {
			return nil, err
		}

		//Leer recetas

	}
	return recetas, nil
}

func LeerToken(origen io.Reader, decodificador xml.Decoder) (xml.Token, error) {
	token, err := decodificador.Token()
	if err == nil {
		return token, nil
	} else {
		return nil, err
	}
}
*/
