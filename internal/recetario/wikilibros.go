package recetario

import (
	"encoding/xml"
	"io"
)

func LeerRecetas(origen io.Reader) (map[string]Receta, error) {
	recetas := make(map[string]Receta)
	decodificador := xml.NewDecoder(origen)
	// Leer el documento a través del decodificador
	return recetas, nil
}
