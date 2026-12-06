package sports

import (
	"context"
	"strings"
	"testing"
	"time"

	"homedash/internal/network"
)

// Jolpica (la API de F1) devuelve 403 al User-Agent de navegador: bloquea a los scrapers
// que se disfrazan. El panel usaba un UA de Chrome para TODAS las fuentes y por eso el
// bloque de F1 desaparecia con "Sin carreras" — sin log, invisible.
//
// ESPN (futbol) es al reves: exige UA de navegador. De ahi que el UA sea por request.
func TestJolpicaAceptaElUADelPanel(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
	defer cancel()

	url := "https://api.jolpi.ca/ergast/f1/current/next.json"
	resp, err := network.FetchSecureConUA(ctx, url, network.UAHomedash)
	if err != nil {
		// El 403 es el bug que este test cuida; un error de red no debe fallar el test.
		if strings.Contains(err.Error(), "HTTP 403") {
			t.Fatalf("jolpica devuelve 403 con UAHomedash: el bloque de F1 va a desaparecer")
		}
		t.Skipf("sin red: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		t.Fatalf("jolpica respondio %d con UAHomedash", resp.StatusCode)
	}
}

// Y que el fetch completo traiga la carrera con sus horarios.
func TestF1TraeSesionesConHora(t *testing.T) {
	if testing.Short() {
		t.Skip("short")
	}
	r := fetchLiveF1(context.Background())
	if r.GrandPrix == "Sin carreras" || r.GrandPrix == "Cargando..." {
		// Puede ser fin de temporada (current/next viene vacio) o falta de red. En los dos
		// casos no hay nada que verificar aca; el test de arriba cubre el 403.
		t.Skipf("sin carrera proxima (%q)", r.GrandPrix)
	}
	t.Logf("%s: %d sesiones", r.GrandPrix, len(r.Sessions))
	if len(r.Sessions) == 0 {
		t.Fatal("la carrera vino sin sesiones")
	}
	for _, s := range r.Sessions {
		if s.Time == "" {
			t.Errorf("%s (%s): sin hora", s.Name, s.Date)
		}
	}
	// La carrera tiene que estar entre las sesiones.
	var hayCarrera bool
	for _, s := range r.Sessions {
		if s.Name == "Race" {
			hayCarrera = true
		}
	}
	if !hayCarrera {
		t.Error("no vino la sesion Race")
	}
}
