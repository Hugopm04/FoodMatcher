package recetario

import "os"

type Cocina struct {
	alimentosRegistrados map[string]struct{}
	recetasRegistradas   map[string]struct{}
	recetasPorNombre     map[string]Receta
}

func (cocina *Cocina) SugerirRecetas(inventario map[string]struct{}, maxMinutos int) ([]string, error) {
	sugeridas := []string{}
	for nombre, receta := range cocina.recetasPorNombre {
		if recetas.minutos > maxMinutos {
			continue
		}
		if !contieneTodos(inventario, receta.ingredientes){
			continue
		}
		sugeridas = append(sugeridas, nombre)
	}

	return sugeridas, nil
}

func contieneTodos(inventario map[string]struct{}, ingredientes map[string]struct{}) bool {
	for ingrediente := ingredientes {
		_, disponible := inventario[ingrediente]
		if !disponible {
			return false
		}
	}
	return true
}

func NewCocina(rutaWikilibros string) (*Cocina, error) {
	cocina := &Cocina{
		alimentosRegistrados: make(map[string]struct{}),
		recetasRegistradas:   make(map[string]struct{}),
		recetasPorNombre:     make(map[string]Receta),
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
