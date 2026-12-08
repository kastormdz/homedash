package sports

import (
	"testing"
	"time"
)

// conCacheDePrueba reemplaza el cache global, corre el test y lo restaura.
// GetSportsDataForUser lee de ahi, no recibe los partidos por parametro.
func conCacheDePrueba(t *testing.T, matches []MatchData) {
	t.Helper()
	cacheMutex.Lock()
	viejo := cachedData
	cachedData = SportsData{AllMatches: matches}
	cacheMutex.Unlock()
	t.Cleanup(func() {
		cacheMutex.Lock()
		cachedData = viejo
		cacheMutex.Unlock()
	})
}

func partidoBoca(status string, cuando time.Time) MatchData {
	return MatchData{
		Team: "Rosario Central", Opponent: "Boca Juniors",
		NormalizedTeam: "rosario central", NormalizedOpponent: "boca juniors",
		Status: status, RawDate: cuando,
		Date: cuando.Format("Mon 02/01"), Time: cuando.Format("15:04"),
		NormalizedTournament: "liga profesional",
	}
}

// El bug: un partido FINAL de ayer seguia siendo "el proximo partido" porque el scoring le
// da el default (2000) a todo lo pasado, y si no hay otro partido del equipo ese default
// gana igual. Se veia un Rosario Central-Boca 24 h despues.
func TestPartidoFinalDeAyerNoSeMuestra(t *testing.T) {
	conCacheDePrueba(t, []MatchData{partidoBoca("FINAL", time.Now().Add(-24*time.Hour))})
	if got := GetSportsDataForUser("boca"); got.Match.Tournament != "Sin partidos agendados" {
		t.Fatalf("mostro un partido finalizado hace 24 h: %s vs %s (%s)", got.Match.Team, got.Match.Opponent, got.Match.Date)
	}
}

// Pero el resultado de hace un rato SI se muestra: a la mañana siguiente queres verlo.
func TestPartidoFinalRecienteSiSeMuestra(t *testing.T) {
	conCacheDePrueba(t, []MatchData{partidoBoca("FINAL", time.Now().Add(-2*time.Hour))})
	if got := GetSportsDataForUser("boca"); got.Match.Opponent != "Boca Juniors" {
		t.Fatalf("no mostro el resultado de hace 2 h: %+v", got)
	}
}

// Y que el filtro no tape al proximo partido: con un FINAL viejo y uno futuro, gana el
// futuro (el viejo se descarta antes de puntuar).
func TestElFuturoGanaSobreUnFinalViejo(t *testing.T) {
	conCacheDePrueba(t, []MatchData{
		partidoBoca("FINAL", time.Now().Add(-24*time.Hour)),
		partidoBoca("SCHEDULED", time.Now().Add(72*time.Hour)),
	})
	if got := GetSportsDataForUser("boca"); got.Match.Status != "SCHEDULED" {
		t.Fatalf("mostro %q en vez del partido futuro", got.Match.Status)
	}
}

// Un FINAL justo en el borde: 11 h se muestra, 13 h no.
func TestVentanaDeResultado(t *testing.T) {
	if ventanaResultado != 12*time.Hour {
		t.Fatalf("ventanaResultado = %v, quiero 12h", ventanaResultado)
	}
	casos := []struct {
		horas   float64
		mostrar bool
	}{
		{11, true},
		{13, false},
	}
	for _, c := range casos {
		conCacheDePrueba(t, []MatchData{
			partidoBoca("FINAL", time.Now().Add(-time.Duration(c.horas*float64(time.Hour)))),
		})
		got := GetSportsDataForUser("boca")
		mostro := got.Match.Tournament != "Sin partidos agendados"
		if mostro != c.mostrar {
			t.Errorf("hace %.0f h: mostro=%v, quiero %v", c.horas, mostro, c.mostrar)
		}
	}
}
