package recetario

type Cocina struct {
	alimentosRegistrados  map[string]struct{}
	recetasRegistradas    map[string]struct{}
	usuariosRegistrados   map[string]struct{}
	restriccionPorUsuario map[string]RestriccionUsuario
	recetasPorNombre      map[string]Receta
	alergenoPorAlimento   map[string]map[Alergeno]struct{}
	inventarioPorUsuario  map[string]map[string]struct{}
}

func NewCocina() (*Cocina, error) {
	cocina := &Cocina{
		alimentosRegistrados:  make(map[string]struct{}),
		recetasRegistradas:    make(map[string]struct{}),
		usuariosRegistrados:   make(map[string]struct{}),
		restriccionPorUsuario: make(map[string]RestriccionUsuario),
		recetasPorNombre:      make(map[string]Receta),
		alergenoPorAlimento:   make(map[string]map[Alergeno]struct{}),
		inventarioPorUsuario:  make(map[string]map[string]struct{}),
	}

	return cocina, nil
}

func (cocina *Cocina) registrarReceta(nombre string, receta Receta) {
	cocina.recetasRegistradas[nombre] = struct{}{}
	cocina.recetasPorNombre[nombre] = receta
	for ingrediente := range receta.ingredientes {
		cocina.alimentosRegistrados[ingrediente] = struct{}{}
	}
}
