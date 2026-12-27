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
