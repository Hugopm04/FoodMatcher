package recetario

import "os"

type Cocina struct {
	alimentosRegistrados  map[string]struct{}
	recetasRegistradas    map[string]struct{}
	usuariosRegistrados   map[string]struct{}
	restriccionPorUsuario map[string]RestriccionUsuario
	recetasPorNombre      map[string]Receta
	alergenoPorAlimento   map[string]map[Alergeno]struct{}
	inventarioPorUsuario  map[string]map[string]struct{}
}

func NewCocina(rutaWikilibros string) (*Cocina, error) {
	cocina := &Cocina{
		alimentosRegistrados:  make(map[string]struct{}),
		recetasRegistradas:    make(map[string]struct{}),
		usuariosRegistrados:   make(map[string]struct{}),
		restriccionPorUsuario: make(map[string]RestriccionUsuario),
		recetasPorNombre:      make(map[string]Receta),
		alergenoPorAlimento:   make(map[string]map[Alergeno]struct{}),
		inventarioPorUsuario:  make(map[string]map[string]struct{}),
	}
	err := cocina.cargarRecetas(rutaWikilibros)
	if err != nil {
		return nil, err
	}
	return cocina, nil
}

func (cocina *Cocina) cargarRecetas(ruta string) error {
	archivo, err := os.Open(ruta)
	if err != nil {
		return err
	}
	defer archivo.Close()

	recetas, err := LeerRecetas(archivo)
	if err != nil {
		return err
	}

	for nombre, receta := range recetas {
		cocina.registrarReceta(nombre, receta)
	}

	return nil
}

func (cocina *Cocina) registrarReceta(nombre string, receta Receta) {
	cocina.recetasRegistradas[nombre] = struct{}{}
	cocina.recetasPorNombre[nombre] = receta
	for ingrediente := range receta.ingredientes {
		cocina.alimentosRegistrados[ingrediente] = struct{}{}
	}
}
