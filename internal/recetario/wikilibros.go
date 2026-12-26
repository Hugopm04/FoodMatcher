package recetario

import (
	"encoding/xml"
	"io"
	"regexp"
	"strconv"
	"strings"
)

const prefijoReceta = "Artes culinarias/Recetas/"

var (
	patronIngrediente = regexp.MustCompile("\\{\\{ing\\|\\s*([^|\\}\\s][^|}]*)")

	patronCampoTiempo = regexp.MustCompile("tiempo\\s*=([^|\\n]*)")
	patronDuracion    = regexp.MustCompile("^\\s*(\\d+)\\s*(h\\w*|min\\w*|\\(min\\))?\\.?\\s*$")
)

func LeerRecetas(origen io.Reader) (map[string]Receta, error) {
	recetas := make(map[string]Receta)
	decodificador := xml.NewDecoder(origen)
	for {
		nombre, receta, valida, err := leerPagina(decodificador)
		if err == io.EOF {
			return recetas, nil
		}
		if err != nil {
			return nil, err
		}
		if !valida {
			continue
		}
		recetas[nombre] = receta
	}
}

func leerPagina(decodificador *xml.Decoder) (string, Receta, bool, error) {
	titulo, err := siguienteContenido(decodificador, "title")
	if err != nil {
		return "", Receta{}, false, err
	}
	nombre, esReceta := strings.CutPrefix(titulo, prefijoReceta)
	if !esReceta {
		return "", Receta{}, false, nil
	}
	texto, err := siguienteContenido(decodificador, "text")
	if err != nil {
		return "", Receta{}, false, err
	}
	ingredientes := leerIngredientes(texto)
	minutos := leerMinutos(texto)
	receta, err := NewReceta(ingredientes, minutos)
	if err != nil {
		return "", Receta{}, false, nil
	}
	return nombre, receta, true, nil
}

func leerMinutos(texto string) int {
	patrones := patronCampoTiempo.FindAllStringSubmatch(texto, -1)
	for _, patron := range patrones {
		minutos := leerDuracion(patron[1])
		if minutos > 0 {
			return minutos
		}

	}
	return 0
}

func leerDuracion(valor string) int {
	patron := patronDuracion.FindStringSubmatch(valor)
	if patron == nil {
		return 0
	}
	minutos, err := strconv.Atoi(patron[1])
	if err != nil {
		return 0
	}
	unidad := strings.ToLower(patron[2])
	if strings.HasPrefix(unidad, "h") {
		minutos *= 60
	}
	return minutos
}

func leerIngredientes(texto string) map[string]struct{} {
	ingredientes := make(map[string]struct{})
	patrones := patronIngrediente.FindAllStringSubmatch(texto, -1)
	for _, patron := range patrones {
		ingrediente := strings.TrimSpace(patron[1])
		if ingrediente == "" {
			continue
		}
		ingrediente = strings.ToLower(ingrediente)
		ingredientes[ingrediente] = struct{}{}
	}
	return ingredientes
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
