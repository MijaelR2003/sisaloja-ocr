package parser

import (
	"strings"
)

// nameParticles se unen a la palabra siguiente: "DE LA CRUZ" es un solo apellido y "DEL CARMEN" un solo nombre.
var nameParticles = map[string]bool{"DE": true, "DEL": true, "LA": true, "LAS": true, "LOS": true, "VDA": true}

// joinParticles agrupa las partículas con su palabra. Las que quedan sueltas al final se descartan.
func joinParticles(words []string) []string {
	var out []string
	prefix := ""
	for _, w := range words {
		if nameParticles[strings.ToUpper(w)] {
			prefix += w + " "
			continue
		}
		out = append(out, prefix+w)
		prefix = ""
	}
	return out
}

// nameCore devuelve la palabra principal de un grupo: "CRUZ" en "DE LA CRUZ".
func nameCore(unit string) string {
	return unit[strings.LastIndexByte(unit, ' ')+1:]
}

func isFirstName(unit string) bool {
	w := strings.ToUpper(nameCore(unit))
	return boliviaFirstNamesSet[w] || boliviaFirstNamesSet[foldAccents(w)]
}

func isSurname(unit string) bool {
	w := strings.ToUpper(nameCore(unit))
	return boliviaSurnamesSet[w] || boliviaSurnamesSet[foldAccents(w)]
}

func countNameUnits(s string) int { return len(joinParticles(strings.Fields(s))) }

// preferPrintedName corrige el nombre de la MRZ con el impreso. Los dígitos de control de la MRZ no cubren el nombre,
// así que una letra mal leída pasa inadvertida; además la MRZ no tiene tildes ni ñ.
func preferPrintedName(mrz, printed string) string {
	m, p := strings.Fields(mrz), strings.Fields(printed)
	if len(m) == 0 || len(m) != len(p) {
		return mrz
	}
	for i := range m {
		a, b := foldName(m[i]), foldName(p[i])
		if a == b || (len(b) >= 4 && editDistance(a, b) <= 2 && knownName(b) && !knownName(a)) {
			m[i] = p[i]
		}
	}
	return strings.Join(m, " ")
}

func foldName(s string) string { return strings.ReplaceAll(foldAccents(s), "Ñ", "N") }

func knownName(w string) bool { return boliviaFirstNamesSet[w] || boliviaSurnamesSet[w] }

func editDistance(a, b string) int {
	prev := make([]int, len(b)+1)
	for j := range prev {
		prev[j] = j
	}
	for i := 1; i <= len(a); i++ {
		cur := make([]int, len(b)+1)
		cur[0] = i
		for j := 1; j <= len(b); j++ {
			cost := 1
			if a[i-1] == b[j-1] {
				cost = 0
			}
			cur[j] = min(prev[j]+1, cur[j-1]+1, prev[j-1]+cost)
		}
		prev = cur
	}
	return prev[len(b)]
}

// MergeResults fusiona dos lecturas. Una MRZ con dígitos de control correctos manda en nacimiento, sexo y nacionalidad,
// y un sexo deducido del nombre nunca reemplaza al impreso. Devuelve si el sexo final es una deducción.
func MergeResults(a, b ParseResult) (DocumentFields, bool) {
	af, bf := a.Fields, b.Fields
	if a.GenderGuessed {
		af.Gender = ""
	}
	if b.GenderGuessed {
		bf.Gender = ""
	}
	out := MergeFieldsWithMRZPriority(af, a.DetectedMRZ, bf, b.DetectedMRZ)
	if a.DetectedMRZ != b.DetectedMRZ && out.FirstName != "" && out.LastName != "" {
		printed := bf
		if b.DetectedMRZ {
			printed = af
		}
		out.FirstName = preferPrintedName(out.FirstName, printed.FirstName)
		out.LastName = preferPrintedName(out.LastName, printed.LastName)
		out.FullName = out.FirstName + " " + out.LastName
	}
	if a.MRZVerified != b.MRZVerified {
		v := af
		if b.MRZVerified {
			v = bf
		}
		out.BirthDate = firstNonEmpty(v.BirthDate, out.BirthDate)
		out.Gender = firstNonEmpty(v.Gender, out.Gender)
		out.Nationality = firstNonEmpty(v.Nationality, out.Nationality)
	}
	if out.Gender == "" {
		out.Gender = InferGenderFromBoliviaFirstName(out.FirstName)
		return out, out.Gender != ""
	}
	return out, false
}

// moreNationalities amplía countryCodeMap para viajeros de otros países. Van aparte porque countryCodeMap también
// se usa para reconocer líneas dañadas, y con más códigos habría coincidencias por azar.
var moreNationalities = map[string]string{
	"D": "Alemana", "FRA": "Francesa", "GBR": "Británica", "ITA": "Italiana", "PRT": "Portuguesa", "NLD": "Neerlandesa",
	"BEL": "Belga", "CHE": "Suiza", "AUT": "Austriaca", "SWE": "Sueca", "NOR": "Noruega", "DNK": "Danesa", "FIN": "Finlandesa",
	"POL": "Polaca", "CZE": "Checa", "RUS": "Rusa", "UKR": "Ucraniana", "IRL": "Irlandesa", "GRC": "Griega", "ROU": "Rumana",
	"CAN": "Canadiense", "CUB": "Cubana", "DOM": "Dominicana", "PAN": "Panameña", "CRI": "Costarricense", "GTM": "Guatemalteca",
	"HND": "Hondureña", "SLV": "Salvadoreña", "NIC": "Nicaragüense", "HTI": "Haitiana", "CHN": "China", "JPN": "Japonesa",
	"KOR": "Surcoreana", "IND": "India", "ISR": "Israelí", "TUR": "Turca", "AUS": "Australiana", "NZL": "Neozelandesa", "ZAF": "Sudafricana",
}

func nationalityFor(code string) string {
	code = strings.TrimRight(fixMRZLetters(code), "<")
	return firstNonEmpty(countryCodeMap[code], moreNationalities[code])
}
