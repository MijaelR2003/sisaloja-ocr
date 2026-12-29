package parser

import (
	"sort"
	"strings"
	"testing"
)

func sortedPlainNames(set map[string]bool) []string {
	var out []string
	for k := range set {
		if foldAccents(k) == k && !strings.ContainsAny(k, " Ñ") {
			out = append(out, k)
		}
	}
	sort.Strings(out)
	return out
}

// Recorre todos los apellidos conocidos para detectar los que se confunden con códigos de país,
// ciudades, etiquetas o tipos de documento (ej. COCA<PEREZ, PACHECO, MURILLO, CALLE).
func TestEverySurnameKeepsIdentity(t *testing.T) {
	surnames, firstNames := sortedPlainNames(boliviaSurnamesSet), sortedPlainNames(boliviaFirstNamesSet)
	for i, a := range surnames {
		for _, b := range []string{"PEREZ", surnames[(i*7+13)%len(surnames)]} {
			if a == b {
				continue
			}
			name := firstNames[(i*5+3)%len(firstNames)]
			want := DocumentFields{DocumentType: "CI", Nationality: "Boliviana", BirthDate: "1992-05-14", FullName: toTitleCase(name + " " + a + " " + b)}
			for layout, text := range map[string]string{
				"mrz":       "IDBOL8392011<<6<<<<<<<<<<<<<<<\n9205141M3011205BOL<<<<<<<<<<<0\n" + a + "<" + b + "<<" + name + "<<<<<<<<",
				"etiquetas": "ESTADO PLURINACIONAL DE BOLIVIA\nN° 8392011 LP\nNOMBRES: " + name + "\nAPELLIDOS: " + a + " " + b + "\nFECHA DE NACIMIENTO: 14/05/1992\nEMISION: 10/11/2015",
				"clasico":   "CEDULA DE IDENTIDAD BOLIVIA\nN° 8392011\nPERTENECEN A: " + name + " " + a + " " + b + "\nNACIDO EL 14 DE MAYO DE 1992",
			} {
				f := ParseDocumentText(text).Fields
				got := DocumentFields{DocumentType: f.DocumentType, Nationality: f.Nationality, BirthDate: f.BirthDate, FullName: f.FullName, OriginCity: f.OriginCity}
				if got != want || onlyDigits(f.DocumentNumber) != "8392011" {
					t.Errorf("%s, %s %s %s: got %+v", layout, name, a, b, f)
				}
			}
		}
	}
}
