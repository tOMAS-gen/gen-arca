package scenario

// Datos de prueba publicados por ARCA para homologación
// (docs-afip-original/assets/files/ws_sr_padron_a4__datos-prueba-padron-a4.txt).
var (
	fisicas = []int64{
		20002307554, 20002460123, 20188192514, 20221062583, 20200083394,
		20220707513, 20221124643, 20221064233, 20201731594, 20201797064,
	}
	cuiles = []int64{
		20203032723, 20168598204, 20188153853, 20002195624, 20002400783,
		20187850143, 20187908303, 20187986843, 20188027963, 20187387443,
	}
	juridicas = []int64{
		30202020204, 30558515305, 30558521135, 30558525025, 30558525645,
		30558529535, 30558535365, 30558535985, 30558539565, 30558564675,
	}
)

// TestCUITs devuelve un conjunto de CUITs de prueba. "muestra" toma dos de cada tipo.
//
// 20002307554 (fisicas[0]) falla en homologación con "No es posible calcular el id AT"
// (dato de ARCA, visto el 2026-10-18; arrastra a GetPersonaList si está en la lista),
// por eso la muestra no la usa. Sigue en "fisicas" y "todas" para detectar si ARCA lo corrige.
func TestCUITs(set string) ([]int64, bool) {
	switch set {
	case "muestra":
		return []int64{fisicas[1], fisicas[2], cuiles[0], cuiles[1], juridicas[0], juridicas[1]}, true
	case "fisicas":
		return fisicas, true
	case "cuiles":
		return cuiles, true
	case "juridicas":
		return juridicas, true
	case "todas":
		return append(append(append([]int64{}, fisicas...), cuiles...), juridicas...), true
	}
	return nil, false
}
