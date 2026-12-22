package recetario

type Receta struct {
	ingredientes map[string]struct{}
	minutos      int
}

func NuevaReceta(ingredientes map[string]struct{}, minutos int) (Receta, error) {
	copia_ing := make(map[string]struct{}, len(ingredientes))
	for ing := range ingredientes {
		copia_ing[ing] = struct{}{}
	}
	return Receta{ingredientes: copia_ing, minutos: minutos}, nil

}
