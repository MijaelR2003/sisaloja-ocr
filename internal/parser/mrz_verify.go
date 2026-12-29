package parser

import (
	"regexp"
	"strings"
)

const (
	ConfidenceMRZVerified   = "ALTA (MRZ Verificado)"
	ConfidenceMRZUnverified = "MEDIA (MRZ sin verificar)"
	ConfidenceSEGIP         = "MEDIA-ALTA (Carnet boliviano)" // sin dígitos de control no hay nada verificado
	ConfidenceMediumHigh    = "MEDIA-ALTA"
	ConfidencePartial       = "PARCIAL"
	ConfidenceAI            = "MEDIA (IA Multimodal)"
)

var (
	// TD1 línea 2: nacimiento(6) + control, sexo, vencimiento(6) + control, país(3).
	reVerifyTD1Line2 = regexp.MustCompile(`([0-9OQDILSZB]{6})([0-9OQDILSZB])[MF<][0-9OQDILSZB]{6}[0-9OQDILSZB]([A-Z0-9<]{3})`)
	// TD3 línea 2: documento(9) + control, país(3), nacimiento(6) + control, sexo.
	reVerifyTD3Line2 = regexp.MustCompile(`^([A-Z0-9<]{9})([0-9OQDILSZB])([A-Z08][A-Z08<]{2})([0-9OQDILSZB]{6})([0-9OQDILSZB])([MF<])`)
)

// mrzChecks reúne los números y fechas de nacimiento cuyo dígito de control ICAO 9303 es correcto.
type mrzChecks struct {
	docs       map[string]bool
	birthDates map[string]bool
}

func collectMRZChecks(lines []string) mrzChecks {
	c := mrzChecks{docs: map[string]bool{}, birthDates: map[string]bool{}}
	replacer := strings.NewReplacer(" ", "", "\t", "", "«", "<", "»", "<", "‹", "<", "›", "<")

	for _, line := range lines {
		norm := replacer.Replace(strings.ToUpper(line))

		if m := reBolMRZLine1Prefix.FindStringSubmatch(norm); m != nil {
			if doc := checkedBoliviaDoc(firstNonEmpty(m[1], m[2])); doc != "" {
				c.docs[doc] = true
			}
		} else if m := matchTD1Line1(norm); m != nil && len(m[2]) >= 10 {
			c.addDoc(m[2][:9], m[2][9:10])
		}

		if m := reVerifyTD1Line2.FindStringSubmatch(norm); m != nil && nationalityFor(m[3]) != "" {
			c.addBirthDate(m[1], m[2])
		}
		if m := reVerifyTD3Line2.FindStringSubmatch(norm); m != nil {
			c.addDoc(m[1], m[2])
			c.addBirthDate(m[4], m[5])
		}
	}
	return c
}

func (c mrzChecks) addDoc(field, check string) {
	doc := strings.TrimRight(field, "<")
	if len(doc) >= 5 && !strings.Contains(doc, "<") && fixMRZDigits(check) == string(icaoCheckDigit(field)) {
		c.docs[doc] = true
	}
}

func (c mrzChecks) addBirthDate(yymmdd, check string) {
	if fixMRZDigits(check) != string(icaoCheckDigit(fixMRZDigits(yymmdd))) {
		return
	}
	if date := parseMRZDate(yymmdd); date != "" {
		c.birthDates[date] = true
	}
}

// checkedBoliviaDoc devuelve el CI solo si el dígito de control está en su posición ICAO (la 10) y es correcto.
// Es más estricta que extractBoliviaMRZDocNumber, que prueba varias posiciones para rescatar lecturas dañadas:
// esa búsqueda sirve para proponer un número, pero acierta por azar demasiado a menudo como para verificarlo.
func checkedBoliviaDoc(payload string) string {
	if len(payload) < 10 {
		return ""
	}
	field := payload[:9]
	end := strings.IndexAny(field, "<KCXE")
	if end == -1 {
		end = len(field)
	}
	if strings.Trim(field[end:], "<KCXE") != "" {
		return ""
	}
	doc := fixMRZDigits(field[:end])
	if len(doc) < 5 || onlyDigits(doc) != doc || fixMRZDigits(payload[9:10]) != string(icaoCheckDigit(doc)) {
		return ""
	}
	return doc
}

// verifies indica si el número y la fecha de nacimiento finales son los que respaldan los dígitos de control.
func (c mrzChecks) verifies(f DocumentFields) bool {
	if !c.birthDates[f.BirthDate] {
		return false
	}
	return c.docs[cleanAlnum(strings.ToUpper(f.DocumentNumber))] || c.docs[baseDigitsBeforeDash(f.DocumentNumber)]
}

// MRZStillVerified indica si, tras fusionar lecturas, los campos siguen respaldados por alguna fuente verificada.
func MRZStillVerified(merged DocumentFields, sources ...ParseResult) bool {
	for _, s := range sources {
		if s.MRZVerified && s.Fields.BirthDate == merged.BirthDate &&
			baseDigitsBeforeDash(s.Fields.DocumentNumber) == baseDigitsBeforeDash(merged.DocumentNumber) {
			return true
		}
	}
	return false
}

// RateConfidence calcula la confianza del resultado. Un MRZ detectado cuyos dígitos de control
// no cuadran nunca es ALTA, aunque se hayan podido leer todos los campos.
func RateConfidence(r ParseResult) string {
	hasIdentity := r.Fields.FullName != "" && r.Fields.DocumentNumber != ""
	switch {
	case r.MRZVerified:
		return ConfidenceMRZVerified
	case r.DetectedMRZ && hasIdentity:
		return ConfidenceMRZUnverified
	case r.DetectedMRZ:
		return ConfidencePartial
	case r.IsBolivia && hasIdentity:
		return ConfidenceSEGIP
	case countNonEmpty(r.Fields) >= 3:
		return ConfidenceMediumHigh
	}
	return ConfidencePartial
}
