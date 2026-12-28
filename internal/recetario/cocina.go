package recetario

type Cocina struct {
	alimentos_registrados  map[string]struct{}
	recetas_registradas    map[string]struct{}
	usuarios_registrados   map[string]struct{}
	recetas_por_nombre     map[string]Receta
	inventario_por_usuario map[string]map[string]struct{}
}
