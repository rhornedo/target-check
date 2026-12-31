package engine

import (
	"strings"
	"testing"
)

// Original parallel cue triples, separate from the embedded training files.
// Each row expresses one idea. These are clustered examples, not 108 independent samples.
var subtitleTriples = [][3]string{
	{"No way!", "¡Ni hablar!", "Pas question !"},
	{"You're kidding.", "¿En serio?", "Tu plaisantes."},
	{"Maybe later.", "Tal vez luego.", "Peut-être après."},
	{"Sorry!", "¡Perdón!", "Pardon !"},
	{"Was that thunder?", "¿Fue un trueno?", "C'était le tonnerre ?"},
	{"I can barely see the road.", "Apenas se ve el camino.", "Je vois à peine la route."},
	{"Tell me you're not driving in this storm.", "Dime que no vas a manejar con esta tormenta.", "Ne me dis pas que tu vas conduire par cet orage."},
	{"The forecast was wrong again.", "Otra vez falló el pronóstico.", "La météo s'est encore trompée."},
	{"Do we have any candles?", "¿Tenemos velas en casa?", "On a des bougies ?"},
	{"Try the green cupboard.", "Busca en la alacena verde.", "Regarde dans le placard vert."},
	{"I found a flashlight instead.", "Encontré una linterna.", "J'ai trouvé une lampe de poche."},
	{"Does it have batteries?", "¿Tiene pilas?", "Il y a des piles dedans ?"},
	{"Turn the handle clockwise.", "Gira la manija hacia la derecha.", "Tournez la poignée dans le sens des aiguilles d'une montre."},
	{"Watch the shadow on the wall.", "Fíjate en la sombra de la pared.", "Regarde l'ombre sur le mur."},
	{"That looks like a rabbit.", "Parece un conejo.", "On dirait un lapin."},
	{"Those aren't ears, they're wings!", "¡No son orejas, son alas!", "Ce ne sont pas des oreilles, ce sont des ailes !"},
	{"We could still make the final.", "Aún podemos llegar a la final.", "On peut encore atteindre la finale."},
	{"We're down by two goals.", "Vamos perdiendo por dos goles.", "On a deux buts de retard."},
	{"She's faster than I expected.", "Es más rápida de lo que esperaba.", "Elle est plus rapide que prévu."},
	{"I trained with her in March.", "Entrené con ella en marzo.", "Je me suis entraîné avec elle en mars."},
	{"The crowd is on its feet.", "El público está de pie.", "Le public est debout."},
	{"Five seconds on the clock!", "¡Quedan cinco segundos!", "Plus que cinq secondes !"},
	{"What a wonderful surprise!", "¡Qué sorpresa tan bonita!", "Quelle belle surprise !"},
	{"Give me a hand with this frame.", "Ayúdame con este marco.", "Aide-moi avec ce cadre."},
	{"Why is the glass cracked?", "¿Por qué está roto el vidrio?", "Pourquoi la vitre est-elle fendue ?"},
	{"We packed it too tightly.", "Lo empacamos demasiado apretado.", "On l'a emballé trop serré."},
	{"The repairs cost $130.", "La reparación costó 130 dólares.", "Les réparations ont coûté 130 dollars."},
	{"Your receipt is in the bag.", "Tu recibo está en la bolsa.", "Votre reçu est dans le sac."},
	{"[wind] We need a bigger tent.", "[viento] Necesitamos una carpa más grande.", "[vent] Il nous faut une tente plus grande."},
	{"<i>Keep the fire going.</i>", "<i>Que no se apague el fuego.</i>", "<i>Entretenez le feu.</i>"},
	{"HAVE YOU SEEN MY BOOTS?", "¿HAS VISTO MIS BOTAS?", "TU AS VU MES BOTTES ?"},
	{"Leave them by the rocks.", "Déjalas cerca de las rocas.", "Laisse-les près des rochers."},
	{"There's sand in my socks.", "Tengo arena en los calcetines.", "J'ai du sable dans mes chaussettes."},
	{"Nobody brought a towel.", "Nadie trajo una toalla.", "Personne n'a apporté de serviette."},
	{"Isn't this the wrong trail?", "¿No nos equivocamos de sendero?", "On ne s'est pas trompés de sentier ?"},
	{"It goes straight to the lake.", "Va directo al lago.", "Il mène tout droit au lac."},
}

func TestLanguageAbstention(t *testing.T) {
	for _, line := range []string{
		"", "[music playing softly in the background]", "OK.", "How are you?", "Un café", "Mon ami",
		"Toronto Toronto Toronto!", "Anna Keller, Anna Keller", "12:07 --> 13:04",
		"Mia, Luis, Charles et Charlotte", "嗨 你好 我不知道为什么", "1234 5678 90", strings.Repeat("why ", 5000),
	} {
		if got := DetectLanguage(line); got != "unknown" {
			t.Errorf("expected abstention for %q, got %s", line, got)
		}
	}
}

func TestLanguageInvariance(t *testing.T) {
	for code, line := range map[string]string{
		"en": "This is the first time we have seen it.",
		"es": "No tenemos tiempo para hacer esto.",
		"fr": "Je ne suis pas là pour ça.",
	} {
		for _, s := range []string{line, strings.ToUpper(line), "<v Tom><i>" + line + "</i></v>", "[footsteps] " + line, "<i>" + strings.ToUpper(line) + "</i>"} {
			if got := DetectLanguage(s); got != code {
				t.Errorf("expected %s for %q, got %s", code, s, got)
			}
		}
	}
}

func BenchmarkLanguage5000(b *testing.B) {
	for b.Loop() {
		for j := 0; j < 5000; j++ {
			DetectLanguage(subtitleTriples[(j/3)%len(subtitleTriples)][j%3])
		}
	}
}

// Probe domain shift separately. Restaurant menus, signage and instructions
// often share vocabulary across the three languages.
var subtitleFragments = [][3]string{
	{"National park entrance", "Entrada al parque nacional", "Entrée du parc national"},
	{"Express service to Toronto", "Servicio exprés a Toronto", "Service express vers Toronto"},
	{"Reservations by telephone", "Reservaciones por teléfono", "Réservations par téléphone"},
	{"Access restricted to personnel", "Acceso restringido al personal", "Accès réservé au personnel"},
	{"Central information desk", "Módulo central de información", "Bureau central d'information"},
	{"Exhibition of modern art", "Exposición de arte moderno", "Exposition d'art moderne"},
	{"Restaurant and bar", "Restaurante y bar", "Restaurant et bar"},
	{"Emergency services only", "Solo servicios de emergencia", "Services d'urgence uniquement"},
	{"Annual conference of directors", "Conferencia anual de directores", "Conférence annuelle des directeurs"},
	{"Free admission for students", "Entrada libre para estudiantes", "Entrée gratuite pour les étudiants"},
	{"The final performance", "La actuación final", "La performance finale"},
	{"End of the interview", "Fin de la entrevista", "Fin de l'entretien"},
}

// Aggregate assertions keep the evaluation table in LANGUAGE.md reproducible.
func TestLanguageReview(t *testing.T) {
	var train string
	for _, code := range languageCodes {
		raw, err := languageTraining.ReadFile("training/" + code + ".txt")
		if err != nil {
			t.Fatal(err)
		}
		train += strings.ToLower(string(raw))
	}
	for _, suite := range []struct {
		name       string
		rows       [][3]string
		identified [3]int
	}{
		{"Dialogue", subtitleTriples, [3]int{32, 20, 28}},
		{"Fragments", subtitleFragments, [3]int{3, 0, 3}},
	} {
		t.Run(suite.name, func(t *testing.T) {
			var identified [3]int
			for _, row := range suite.rows {
				for i, line := range row {
					if strings.Contains(train, strings.ToLower(line)) {
						t.Fatalf("training overlap: %q", line)
					}
					got := DetectLanguage(line)
					if got == "unknown" {
						continue
					}
					if got != languageCodes[i] {
						t.Errorf("%q labelled %s, expected %s", line, got, languageCodes[i])
						continue
					}
					identified[i]++
				}
			}
			for i, code := range languageCodes {
				t.Logf("%s identified=%d of %d", code, identified[i], len(suite.rows))
			}
			if identified != suite.identified {
				t.Errorf("results changed; review LANGUAGE.md")
			}
		})
	}
}
