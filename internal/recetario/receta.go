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

func NewReceta(ingredientes map[string]struct{}, minutos int) (Receta, error) {
	if minutos <= 0 {
		return Receta{}, ErrDuracionNoPositiva
	}

	if len(ingredientes) == 0 {
		return Receta{}, ErrRecetaSinIngredientes
	}

	copiaIng := make(map[string]struct{}, len(ingredientes))
	for ing := range ingredientes {
		copiaIng[ing] = struct{}{}
	}
	return Receta{ingredientes: copiaIng, minutos: minutos}, nil

}
