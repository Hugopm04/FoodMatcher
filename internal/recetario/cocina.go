package recetario

type Cocina struct {
	recetas_registradas map[string]struct{}
	recetas_por_nombre  map[string]Receta
}
