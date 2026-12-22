package recetario

import "errors"

var (
	ErrRecetaSinIngredientes = errors.New("la receta no tiene ingredientes")
	ErrDuracionNoPositiva    = errors.New("la duración debe ser mayor que cero")
)

type Receta struct {
	ingredientes map[string]struct{}
	minutos      int
}

func NuevaReceta(ingredientes map[string]struct{}, minutos int) (Receta, error) {
	if minutos <= 0 {
		return Receta{}, ErrDuracionNoPositiva
	}

	if len(ingredientes) == 0 {
		return Receta{}, ErrRecetaSinIngredientes
	}

	copia_ing := make(map[string]struct{}, len(ingredientes))
	for ing := range ingredientes {
		copia_ing[ing] = struct{}{}
	}
	return Receta{ingredientes: copia_ing, minutos: minutos}, nil

}
