package recetario

import (
	"encoding/xml"
	"io"
	"strings"
)

const prefijoReceta = "Artes culinarias/Recetas/"

func LeerRecetas(origen io.Reader) (map[string]Receta, error) {
	recetas := make(map[string]Receta)
	decodificador := xml.NewDecoder(origen)
	for {
		titulo, err := siguienteContenido(decodificador, "title")
		if err == io.EOF {
			return recetas, nil
		}
		if err != nil {
			return nil, err
		}
		_, esReceta := strings.CutPrefix(titulo, prefijoReceta)
		if !esReceta {
			continue
		}
	}
}

func siguienteContenido(decodificador *xml.Decoder, etiqueta string) (string, error) {
	for {
		token, err := decodificador.Token()
		if err != nil {
			return "", err
		}
		inicio, esInicio := token.(xml.StartElement)
		esLaEtiqueta := esInicio && inicio.Name.Local == etiqueta
		if esLaEtiqueta {
			var contenido string
			err := decodificador.DecodeElement(&contenido, &inicio)
			return contenido, err
		}
	}
}
