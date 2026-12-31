package parser

import (
	"regexp"
	"strings"
)

// BoliviaDocumentAnalysis describe el diagnóstico especializado de un documento boliviano (SEGIP).
type BoliviaDocumentAnalysis struct {
	IsBolivia        bool           `json:"is_bolivia"`
	Subtype          string         `json:"subtype"`           // SEGIP_NUEVO | SEGIP_CLASICO | SEGIP_MRZ_IDBOL | PASAPORTE_BOL
	ExtractionMethod string         `json:"extraction_method"` // MRZ_IDBOL | ETIQUETAS_SEGIP | VENTANA_ESTRUCTURAL_BOLIVIA | TITULAR_CLASICO
	ConfidenceScore  int            `json:"confidence_score"`  // 0 - 100
	Fields           DocumentFields `json:"fields"`
}

// Base léxica incrustada de apellidos frecuentes en Bolivia (Altiplano, Valles y Oriente)
var boliviaSurnamesSet = map[string]bool{
	"MAMANI": true, "QUISPE": true, "CONDORI": true, "CHOQUE": true, "FLORES": true,
	"VARGAS": true, "ROJAS": true, "TORREZ": true, "TORRES": true, "SILVA": true,
	"GUTIERREZ": true, "GUTIÉRREZ": true, "MORALES": true, "PINTO": true, "HUANCA": true,
	"NINA": true, "APAZA": true, "TICONA": true, "CRUZ": true, "MENDOZA": true,
	"GONZALES": true, "GONZALEZ": true, "GONZÁLEZ": true, "RODRIGUEZ": true, "RODRÍGUEZ": true,
	"PEREZ": true, "PÉREZ": true, "LOPEZ": true, "LÓPEZ": true, "GARCIA": true, "GARCÍA": true,
	"SANCHEZ": true, "SÁNCHEZ": true, "FERNANDEZ": true, "FERNÁNDEZ": true, "CAMACHO": true,
	"JUSTINIANO": true, "SAUCEDO": true, "VACA": true, "CUELLAR": true, "CUÉLLAR": true,
	"CHAVEZ": true, "CHÁVEZ": true, "SUAREZ": true, "SUÁREZ": true, "RIVERO": true,
	"HURTADO": true, "ARTEAGA": true, "PAZ": true, "AGUILERA": true, "CASTELLON": true,
	"CASTELLÓN": true, "CLAROS": true, "MONTANO": true, "MONTAÑO": true, "ZURITA": true,
	"LEDEZMA": true, "VILLARROEL": true, "GUZMAN": true, "GUZMÁN": true, "TERCEROS": true,
	"BALDERRAMA": true, "VELASQUEZ": true, "VELÁSQUEZ": true, "AGUILAR": true, "MIRANDA": true,
	"ESPINOZA": true, "CALLISAYA": true, "CALIZAYA": true, "YUJRA": true, "LIMACHI": true,
	"POMA": true, "LAURA": true, "TARQUI": true, "COLQUE": true, "VILLCA": true,
	"COPA": true, "RAMOS": true, "CASTRO": true, "ROMERO": true, "ORTEGA": true,
	"SALAZAR": true, "CABRERA": true, "SOTO": true, "MEDINA": true, "DELGADO": true,
	"MOLINA": true, "ORTIZ": true, "TAPIA": true, "PAREDES": true, "MALDONADO": true,
	"CARRILLO": true, "PENA": true, "PEÑA": true, "RIOS": true, "RÍOS": true,
	"ACOSTA": true, "VEGA": true, "ARANCIBIA": true, "ARCE": true, "ARIAS": true,
	"AYALA": true, "BALDIVIEZO": true, "BARRIENTOS": true, "BEJARANO": true, "BLANCO": true,
	"BORDA": true, "BUSTAMANTE": true, "CABALLERO": true, "CACERES": true, "CÁCERES": true,
	"CALLE": true, "CALLEJAS": true, "CANAVIRI": true, "CARDENAS": true, "CÁRDENAS": true,
	"CARRASCO": true, "CARVAJAL": true, "CASTILLO": true, "CATACORA": true, "CEBALLOS": true,
	"CENTELLAS": true, "CESPEDES": true, "CÉSPEDES": true, "CHAMBI": true, "CHIPANA": true,
	"CHOQUEHUANCA": true, "CHURA": true, "CLAURE": true, "COCA": true, "COLODRO": true,
	"CORDERO": true, "CORONADO": true, "CORTEZ": true, "COSSIO": true, "CRESPO": true,
	"CUETO": true, "DAVALOS": true, "DÁVALOS": true, "DAZA": true, "DIAZ": true, "DÍAZ": true,
	"DORADO": true, "DURAN": true, "DURÁN": true, "ENCINAS": true, "ERGUETA": true,
	"ESCALANTE": true, "ESCOBAR": true, "ESPEJO": true, "ESTRADA": true, "FARFAN": true,
	"FARFÁN": true, "FERRUFINO": true, "FIGUEROA": true, "FRANCO": true, "FUENTES": true,
	"GALARZA": true, "GALLARDO": true, "GALVEZ": true, "GÁLVEZ": true, "GAMARRA": true,
	"GARRIDO": true, "GIL": true, "GOMEZ": true, "GÓMEZ": true, "GOYTIA": true,
	"GRAGEDA": true, "GUARDIA": true, "GUERRA": true, "GUERRERO": true, "GUEVARA": true,
	"GUMUCIO": true, "HERBAS": true, "HEREDIA": true, "HERRERA": true, "HIDALGO": true,
	"HINOJOSA": true, "HOYOS": true, "HUARACHI": true, "HUMEREZ": true, "IBANEZ": true,
	"IBAÑEZ": true, "IBÁÑEZ": true, "ILLANES": true, "IRIARTE": true, "ITURRI": true,
	"JAIMES": true, "JIMENEZ": true, "JIMÉNEZ": true, "JORDAN": true, "JORDÁN": true,
	"JUAREZ": true, "JUÁREZ": true, "LARA": true, "LAZARTE": true, "LAZO": true,
	"LEMA": true, "LEON": true, "LEÓN": true, "LLANOS": true, "LOAYZA": true,
	"LOBO": true, "LORA": true, "LOZADA": true, "LOZANO": true, "LUNA": true,
	"MACHACA": true, "MACIAS": true, "MANSILLA": true, "MARISCAL": true, "MARQUEZ": true,
	"MÁRQUEZ": true, "MARTINEZ": true, "MARTÍNEZ": true, "MAYDANA": true, "MEDRANO": true,
	"MEJIA": true, "MEJÍA": true, "MELGAR": true, "MENDEZ": true, "MÉNDEZ": true,
	"MERCADO": true, "MERIDA": true, "MÉRIDA": true, "MICHEL": true, "MIER": true,
	"MOJICA": true, "MONASTERIO": true, "MONROY": true, "MONTERO": true, "MONTES": true,
	"MONTESINOS": true, "MORENO": true, "MOSCOSO": true, "MOYA": true, "MUNOZ": true,
	"MUÑOZ": true, "MURILLO": true, "NAVARRO": true, "NAVIA": true, "NAVA": true,
	"NOGALES": true, "NUNEZ": true, "NUÑEZ": true, "NÚÑEZ": true, "OBLITAS": true,
	"OCAMPO": true, "OCHOA": true, "OLGUIN": true, "OLIVARES": true, "OLIVERA": true,
	"ORELLANA": true, "ORDONEZ": true, "ORDOÑEZ": true, "OROZCO": true, "OVANDO": true,
	"CHUMACERO": true, "PACHECO": true, "PADILLA": true, "PALACIOS": true, "PALENQUE": true,
	"PANIAGUA": true, "PANTOJA": true, "PARADA": true, "PARDO": true, "PEDRAZA": true,
	"PENARANDA": true, "PEÑARANDA": true, "PERALTA": true, "PEREIRA": true, "PEREDO": true,
	"PIMENTEL": true, "PINEDO": true, "POZO": true, "PRADO": true, "PRIETO": true,
	"PUMA": true, "QUEVEDO": true, "QUINTANA": true, "QUINTEROS": true, "QUIROGA": true,
	"QUISBERT": true, "RAMIREZ": true, "RAMÍREZ": true, "REVOLLO": true, "RIBERA": true,
	"RICO": true, "RIOJA": true, "RIVAS": true, "RIVERA": true, "ROCA": true,
	"ROCABADO": true, "ROCHA": true, "RODAS": true, "ROLDAN": true, "ROLDÁN": true,
	"ROMAN": true, "ROMÁN": true, "ROSALES": true, "ROSSEL": true, "RUIZ": true,
	"SAAVEDRA": true, "SAINZ": true, "SALAS": true, "SALCEDO": true, "SALGUERO": true,
	"SALINAS": true, "SANJINES": true, "SANDOVAL": true, "SANTANA": true, "SANTIVANEZ": true,
	"SANTIVAÑEZ": true, "SANTOS": true, "SARAVIA": true, "SARMIENTO": true, "SERRANO": true,
	"SILES": true, "SOLIZ": true, "SOLIS": true, "SORIA": true, "SORUCO": true,
	"TABOADA": true, "TELLEZ": true, "TÉLLEZ": true, "TERAN": true, "TERÁN": true,
	"TERRAZAS": true, "TEJADA": true, "TITO": true, "TOLEDO": true, "TOLA": true,
	"TORRICO": true, "TUDELA": true, "UGARTE": true, "ULLOA": true, "URIONA": true,
	"URQUIDI": true, "URQUIZO": true, "VALDA": true, "VALDEZ": true, "VALDIVIA": true,
	"VALENCIA": true, "VALENZUELA": true, "VALLE": true, "VALLEJOS": true, "VASQUEZ": true,
	"VÁSQUEZ": true, "VEDIA": true, "VELASCO": true, "VELARDE": true, "VELEZ": true,
	"VENEGAS": true, "VERA": true, "VERDUGUEZ": true, "VIDAURRE": true, "VIDEA": true,
	"VILLEGAS": true, "VIRUEZ": true, "VISCARRA": true, "YANEZ": true, "YAÑEZ": true,
	"ZAMBRANA": true, "ZAMORA": true, "ZAMORANO": true, "ZAPATA": true, "ZARATE": true,
	"ZÁRATE": true, "ZEBALLOS": true, "ZEGARRA": true, "ZELADA": true, "ZENTENO": true,
	"ZUAZO": true, "ZUNIGA": true, "ZUÑIGA": true, "ZÚÑIGA": true,
}

// Base léxica incrustada de nombres de pila frecuentes en Bolivia
var boliviaFirstNamesSet = map[string]bool{
	"MIJAEL": true, "ALEJANDRO": true, "JUAN": true, "CARLOS": true, "JOSE": true, "JOSÉ": true,
	"LUIS": true, "MIGUEL": true, "ANGEL": true, "ÁNGEL": true, "JORGE": true, "MARIO": true,
	"ROBERTO": true, "FERNANDO": true, "DANIEL": true, "DAVID": true, "GABRIEL": true,
	"CRISTIAN": true, "CHRISTIAN": true, "RODRIGO": true, "MARCELO": true, "MAURICIO": true,
	"GONZALO": true, "DIEGO": true, "PABLO": true, "PEDRO": true, "MARCO": true, "MARCOS": true,
	"ANTONIO": true, "JULIO": true, "CESAR": true, "CÉSAR": true, "VICTOR": true, "VÍCTOR": true,
	"HUGO": true, "OSCAR": true, "ÓSCAR": true, "EDGAR": true, "EDWIN": true, "EDDY": true,
	"FRANZ": true, "LIMBERT": true, "LIMBER": true, "GROVER": true, "WILDER": true, "WILMER": true,
	"WILLY": true, "WILSON": true, "MILTON": true, "NELSON": true, "RONALD": true, "RAMIRO": true,
	"RUBEN": true, "RUBÉN": true, "RAUL": true, "RAÚL": true, "SERGIO": true, "GUSTAVO": true,
	"ALVARO": true, "ÁLVARO": true, "ARIEL": true, "ADRIAN": true, "ADRIÁN": true, "ANDRES": true,
	"ANDRÉS": true, "ARTURO": true, "BERNARDO": true, "BORIS": true, "BRUNO": true, "CAMILO": true,
	"CARMELO": true, "CELSO": true, "CLAUDIO": true, "CLEMENTE": true, "DARIO": true, "DARÍO": true,
	"DENIS": true, "DENNIS": true, "EFRAIN": true, "EFRAÍN": true, "ELIAS": true, "ELÍAS": true,
	"ELOY": true, "EMILIO": true, "ENRIQUE": true, "ERICK": true, "ERIK": true, "ERNESTO": true,
	"ESTEBAN": true, "EUGENIO": true, "FABIAN": true, "FABIÁN": true, "FABRICIO": true,
	"FAUSTO": true, "FEDERICO": true, "FELIPE": true, "FELIX": true, "FÉLIX": true, "FIDEL": true,
	"FLAVIO": true, "FRANCISCO": true, "FRANKLIN": true, "FREDDY": true, "GERMAN": true,
	"GERMÁN": true, "GILBERTO": true, "GIOVANI": true, "GREGORIO": true, "GUIDO": true,
	"GUILLERMO": true, "HECTOR": true, "HÉCTOR": true, "HENRY": true, "HERNAN": true,
	"HERNÁN": true, "HILARION": true, "HORACIO": true, "HUMBERTO": true, "IGNACIO": true,
	"IVAN": true, "IVÁN": true, "JAIME": true, "JAVIER": true, "JESUS": true, "JESÚS": true,
	"JHON": true, "JHONNY": true, "JOHNNY": true, "JOAQUIN": true, "JOAQUÍN": true, "JOEL": true,
	"JONATHAN": true, "JOSUE": true, "JOSUÉ": true, "JULIAN": true, "JULIÁN": true, "JUNIOR": true,
	"JUSTO": true, "KEVIN": true, "LEONARDO": true, "LEONEL": true, "LORENZO": true, "LUCAS": true,
	"LUCIO": true, "MANUEL": true, "AGUSTIN": true, "AGUSTÍN": true, "MARTIN": true, "MARTÍN": true,
	"MATEO": true, "MATIAS": true, "MATÍAS": true, "MAX": true, "MAXIMO": true, "MÁXIMO": true,
	"MOISES": true, "MOISÉS": true, "NESTOR": true, "NÉSTOR": true, "NICOLAS": true, "NICOLÁS": true,
	"NOLBERTO": true, "NORBERTO": true, "OCTAVIO": true, "OLIVER": true, "OMAR": true,
	"ORLANDO": true, "OSVALDO": true, "OSWALDO": true, "PATRICIO": true, "PAUL": true, "PAÚL": true,
	"PERCY": true, "RAFAEL": true, "RENE": true, "RENÉ": true, "RICARDO": true, "RICHARD": true,
	"RODOLFO": true, "ROGER": true, "ROLANDO": true, "ROMULO": true, "RÓMULO": true,
	"RUFINO": true, "SAMUEL": true, "SANTIAGO": true, "SAUL": true, "SAÚL": true,
	"SEBASTIAN": true, "SEBASTIÁN": true, "SILVIO": true, "SIMON": true, "SIMÓN": true,
	"TEODORO": true, "TIMOTEO": true, "TOMAS": true, "TOMÁS": true, "VALENTIN": true,
	"VICENTE": true, "VLADIMIR": true, "WALTER": true, "WILLIAM": true, "WILLIAMS": true,
	"YAMIL": true, "YERKO": true, "YURI": true, "ZENON": true, "ALBERTO": true, "ALFREDO": true,
	"ALFONSO": true, "ARMANDO": true, "BENJAMIN": true, "BENJAMÍN": true, "CESAREO": true,
	"MARIA": true, "MARÍA": true, "ANA": true, "CARMEN": true, "ROSA": true, "JUANA": true,
	"ELENA": true, "PATRICIA": true, "CLAUDIA": true, "CARLA": true, "ANDREA": true,
	"DANIELA": true, "GABRIELA": true, "PAOLA": true, "PAMELA": true, "ALEJANDRA": true,
	"FABIOLA": true, "CECILIA": true, "VERONICA": true, "VERÓNICA": true, "SILVIA": true,
	"SANDRA": true, "MONICA": true, "MÓNICA": true, "LOURDES": true, "ELIZABETH": true,
	"BEATRIZ": true, "TERESA": true, "MARTHA": true, "MARTA": true, "SONIA": true,
	"MIRIAM": true, "NELLY": true, "GLADYS": true, "GLADIS": true, "VIRGINIA": true,
	"VICTORIA": true, "VALERIA": true, "VALENTINA": true, "CAMILA": true, "SOFIA": true,
	"SOFÍA": true, "LUCIA": true, "LUCÍA": true, "FERNANDA": true, "NATALIA": true,
	"NICOLE": true, "ADRIANA": true, "ALICIA": true, "AMALIA": true, "AMANDA": true,
	"ANGELA": true, "ÁNGELA": true, "ANGELICA": true, "ANGÉLICA": true, "ANTONIA": true,
	"ARACELI": true, "AURORA": true, "BELEN": true, "BELÉN": true, "BERTHA": true,
	"BLANCA": true, "BRENDA": true, "BRIGIDA": true, "CAROLINA": true, "CATALINA": true,
	"CELESTE": true, "CELIA": true, "CINTIA": true, "CINTHIA": true, "CYNTHIA": true,
	"CLARA": true, "CONCEPCION": true, "CONCEPCIÓN": true, "CONSUELO": true, "CRISTINA": true,
	"DALIA": true, "DAYANA": true, "DELIA": true, "DIANA": true, "DOLORES": true, "DORA": true,
	"EDITH": true, "ELIANA": true, "ELISA": true, "ELSA": true, "ELVIRA": true, "EMILIA": true,
	"ERIKA": true, "ESPERANZA": true, "ESTELA": true, "ESTHER": true, "EUGENIA": true,
	"EVA": true, "EVELYN": true, "FATIMA": true, "FÁTIMA": true, "FELIPA": true, "FLORA": true,
	"FRANCISCA": true, "GEOVANA": true, "GIOVANNA": true, "GLORIA": true, "GRACIELA": true,
	"GUADALUPE": true, "HORTENSIA": true, "INES": true, "INÉS": true, "IRENE": true, "IRIS": true,
	"ISABEL": true, "IVONNE": true, "JACQUELINE": true, "JANET": true, "JANETH": true,
	"JAQUELINE": true, "JESSICA": true, "JIMENA": true, "XIMENA": true, "JOSEFINA": true,
	"JUDITH": true, "JULIA": true, "JULIETA": true, "KAREN": true, "KARINA": true, "KARLA": true,
	"KATHERINE": true, "KATIA": true, "KELLY": true, "LETICIA": true, "LIDIA": true,
	"LILIAN": true, "LILIANA": true, "LINA": true, "LORENA": true, "LUISA": true, "LUZ": true,
	"MABEL": true, "MAGALI": true, "MAGALY": true, "MAGDALENA": true, "MARCELA": true,
	"MARGARITA": true, "MARIANA": true, "MARIBEL": true, "MARICELA": true, "MARINA": true,
	"MARISOL": true, "MARITZA": true, "MARLENE": true, "MARY": true, "MAYRA": true,
	"MELANIA": true, "MELINA": true, "MELISSA": true, "MERCEDES": true, "MICAELA": true,
	"MILENCA": true, "MILENKA": true, "MIREYA": true, "MIRNA": true, "NADIA": true,
	"NANCY": true, "NATIVIDAD": true, "NAYRA": true, "NEISA": true, "NILDA": true,
	"NOELIA": true, "NOEMI": true, "NOEMÍ": true, "NORA": true, "NORMA": true, "OLGA": true,
	"PAULINA": true, "PILAR": true, "PRISCILA": true, "RAQUEL": true, "REBECA": true,
	"REGINA": true, "REINA": true, "ROCIO": true, "ROCÍO": true, "ROMINA": true,
	"ROSARIO": true, "ROSMERY": true, "ROXANA": true, "RUTH": true, "SABINA": true,
	"SARA": true, "SHIRLEY": true, "SOLEDAD": true, "SUSANA": true, "TAMARA": true,
	"TANIA": true, "TATIANA": true, "URSULA": true, "VANESA": true, "VANESSA": true,
	"VIVIANA": true, "WANDA": true, "WENDY": true, "YANETH": true, "YANINA": true,
	"YESENIA": true, "YOLANDA": true, "YOVANA": true, "ZULEMA": true, "ZULMA": true,
}

// Palabras que aparecen en carnets bolivianos (ocupaciones, lugares administrativos, etiquetas)
// usadas en la ventana estructural y limpieza sin bloquear nombres reales como JULIO, MONTERO, MURILLO o TRINIDAD.
var boliviaNonNameWords = map[string]bool{
	"ESTUDIANTE": true, "COMERCIANTE": true, "INGENIERO": true, "INGENIERA": true,
	"ABOGADO": true, "ABOGADA": true, "MEDICO": true, "MÉDICO": true, "DOCENTE": true,
	"PROFESOR": true, "PROFESORA": true, "ARQUITECTO": true, "ARQUITECTA": true,
	"CONTADOR": true, "CONTADORA": true, "ADMINISTRADOR": true, "ADMINISTRADORA": true, "ECONOMISTA": true,
	"CHOFER": true, "CONDUCTOR": true, "MECANICO": true, "MECÁNICO": true, "ALBANIL": true,
	"ALBAÑIL": true, "CARPINTERO": true, "AGRICULTOR": true, "LABORES": true,
	"AMA": true, "EMPLEADO": true, "EMPLEADA": true, "INDEPENDIENTE": true, "JUBILADO": true,
	"JUBILADA": true, "RENTISTA": true, "ENFERMERA": true, "ENFERMERO": true, "ODONTOLOGO": true,
	"ODONTÓLOGO": true, "SISTEMAS": true, "CIVIL": true, "INDUSTRIAL": true, "COMERCIAL": true,
	"TECNICO": true, "TÉCNICO": true, "LICENCIADO": true, "LICENCIADA": true, "AUDITOR": true,
	"AUDITORA": true, "SECRETARIA": true, "SECRETARIO": true, "VENDEDOR": true, "VENDEDORA": true,
	"TRABAJADOR": true, "TRABAJADORA": true, "TRANSPORTISTA": true, "ARTESANO": true, "ARTESANA": true,
	"CONSULTOR": true, "CONSULTORA": true, "PROGRAMADOR": true, "DESARROLLADOR": true,
	"CERCADO": true, "QUILLACOLLO": true, "SACABA": true,
	"WARNES": true, "VIACHA": true, "YACUIBA": true, "RIBERALTA": true, "TUPIZA": true,
	"VILLAZON": true, "VILLAZÓN": true, "UYUNI": true, "ORURO": true, "POTOSI": true, "POTOSÍ": true,
	"TARIJA": true, "SUCRE": true, "CHUQUISACA": true, "COCHABAMBA": true,
	"BENI": true, "PANDO": true, "COBIJA": true, "PROVINCIA": true,
	"DEPARTAMENTO": true, "MUNICIPIO": true, "CANTON": true, "CANTÓN": true, "LOCALIDAD": true, "CIUDAD": true,
	"SECCION": true, "SECCIÓN": true, "SERIE": true,
	"REGISTRADO": true, "REGISTRADA": true, "NACIDO": true, "NACIDA": true, "NATURAL": true,
	"ENERO": true, "FEBRERO": true, "MARZO": true, "AGOSTO": true,
	"SEPTIEMBRE": true, "SETIEMBRE": true, "OCTUBRE": true, "NOVIEMBRE": true, "DICIEMBRE": true,
	"ZONA": true, "CALLE": true, "AVENIDA": true, "BARRIO": true, "URBANIZACION": true,
	"URBANIZACIÓN": true, "VILLA": true, "PASAJE": true, "MANZANO": true, "LOTE": true,
	"EDIFICIO": true, "PISO": true, "DEPTO": true, "URB": true, "AV": true, "NRO": true, "S/N": true,
}

var (
	// Etiquetas SEGIP ultra-tolerantes a errores OCR (0/O, 1/I/l, 8/B, 5/S, 3/E)
	reBolNombresLabel   = regexp.MustCompile(`(?i)\b[MN][O0]M[B8]R[E3][S5]?\b\s*[:.;-]?\s*(.*)$`)
	reBolApellidosLabel = regexp.MustCompile(`(?i)\bAP[E3][LI1]{1,2}[I1l][D0O][O0][S5]?\b\s*[:.;-]?\s*(.*)$`)
	reBolPrimerApLabel  = regexp.MustCompile(`(?i)\b(?:PR[I1l]M[E3]R\s+AP[E3][LI1]{1,2}[I1l][D0O][O0]|1\s*ER\.?\s+AP[E3][LI1]{1,2}[I1l][D0O][O0]|AP[E3][LI1]{1,2}[I1l][D0O][O0]\s+PAT[E3]RN[O0])\b\s*[:.;-]?\s*(.*)$`)
	reBolSegundoApLabel = regexp.MustCompile(`(?i)\b(?:S[E3]GUND[O0]\s+AP[E3][LI1]{1,2}[I1l][D0O][O0]|2\s*D[O0]\.?\s+AP[E3][LI1]{1,2}[I1l][D0O][O0]|AP[E3][LI1]{1,2}[I1l][D0O][O0]\s+MAT[E3]RN[O0])\b\s*[:.;-]?\s*(.*)$`)
	reBolClassicALabel  = regexp.MustCompile(`(?i)^\s*(?:A|4|Ä)\s*(?:[:.;-]\s*|\s+)(.*)$`)
	reBolPertenecenA    = regexp.MustCompile(`(?i)\bP[E3]RT[E3]N[E3]C[E3]N?\s+(?:A|4)\s*[:.;-]?\s*(.*)$`)
	reBolRegistrado     = regexp.MustCompile(`(?i)\bR[E3]G[I1l]STRAD[O0A@]\s*[:.;-]?\s*(.*)$`)
	reBolFirmaTitular   = regexp.MustCompile(`(?i)\b(F[I1l]RMA\s+D[E3]L\s+T[I1l]TULAR|F[I1l]RMA\s+T[I1l]TULAR|HUELLA\s+PULGAR|D[I1l]R[E3]CT[O0]R\s+G[E3]N[E3]RAL)\b`)
	reBolHeaderLine     = regexp.MustCompile(`(?i)\b(ESTAD[O0]\s+PLUR[I1l]NAC[I1l][O0]NAL|S[E3]RV[I1l]C[I1l][O0]\s+G[E3]N[E3]RAL|C[EÉ3]DULA\s+D[E3]\s+[I1l]D[E3]NT[I1l]DAD|S[E3]G[I1l]P|R[E3]PUBL[I1l]CA\s+D[E3]\s+B[O0]L[I1l]V[I1l]A|C[E3]RT[I1l]F[I1l]CA|B[I1l]C[E3]NT[E3]NAR[I1l][O0]|M[I1l]N[I1l]ST[E3]R[I1l][O0]\s+D[E3]\s+G[O0]B[I1l][E3]RN[O0]|P[O0]L[I1l]C[I1l]A\s+(?:NAC[I1l][O0]NAL|B[O0]L[I1l]V[I1l]ANA))\b`)
	reBolSkipMetaLine   = regexp.MustCompile(`(?i)\b(F[E3]CHA\s+D[E3]\s+NAC|NAC[I1l]D[O0]\s+EL|LUGAR\s+D[E3]\s+NAC|[O0]CUPAC[I1l][OÓ0]N|PR[O0]F[E3]S[I1l][OÓ0]N|ESTAD[O0]\s+C[I1l]V[I1l]L|D[O0]M[I1l]C[I1l]L[I1l][O0]|EM[I1l]S[I1l][OÓ0]N|EXP[I1l]RAC[I1l][OÓ0]N|V[E3]NC[I1l]M[I1l][E3]NT[O0]|VAL[I1l]D[E3]Z|VAL[I1l]D[AO]\s+HASTA|V[I1l]G[E3]NC[I1l]A|S[E3]R[I1l][E3]|S[E3]CC[I1l][OÓ0]N|NAC[I1l][O0]NAL[I1l]DAD|GRUP[O0]\s+SANGU[I1l]N[E3][O0]|F[O0]T[O0]GRAF[I1l]A|IMPR[E3]S[I1l][OÓ0]N)\b`)
	reBolStartsMetaLine = regexp.MustCompile(`(?i)^\s*(?:F[E3]CHA|NAC[I1l]D[O0]|LUGAR|[O0]CUPAC[I1l][OÓ0]N|PR[O0]F[E3]S[I1l][OÓ0]N|ESTAD[O0]\s+C[I1l]V[I1l]L|D[O0]M[I1l]C[I1l]L[I1l][O0]|EM[I1l]S[I1l][OÓ0]N|EXP[I1l]RAC[I1l][OÓ0]N|V[E3]NC[I1l]M[I1l][E3]NT[O0]|VAL[I1l]D[E3]Z|VAL[I1l]D[AO]|V[I1l]G[E3]NC[I1l]A|S[E3]R[I1l][E3]|S[E3]CC[I1l][OÓ0]N|NAC[I1l][O0]NAL[I1l]DAD|S[E3]X[O0]|G[EÉ3]N[E3]R[O0]|F[I1l]RMA|HUELLA|N[°ºo.*№]|C\.?\s*I\.?|NRO|GRUP[O0]|OBSERVAC[I1l][O0]NES|EN\s*[:.-])\b`)
	reBolAddressLine    = regexp.MustCompile(`(?i)^\s*(?:ZONA|CALLE|AV\.?|AVENIDA|BARRIO|URB\.?|URBANIZACI[OÓ]N|VILLA|PASAJE)\b`)
	reBolSerieLine      = regexp.MustCompile(`(?i)\b(?:S[E3]R[I1l][E3]|S[E3]CC[I1l][OÓ0]N|F[O0]L[I1l][O0]|PART[I1l]DA|L[I1l]BR[O0]|C[OÓ0]D[I1l]G[O0]|TEL[EÉ]F|CEL)\b`)
	reBolTrapClause     = regexp.MustCompile(`(?i)\b(?:S[E3]R[I1l][E3]|S[E3]CC[I1l][OÓ0]N|F[O0]L[I1l][O0]|PART[I1l]DA|L[I1l]BR[O0]|C[OÓ0]D[I1l]G[O0]|TR[AÁ]M[I1l]T[E3]|TEL[EÉ3]F(?:[O0]N[O0])?|CEL(?:ULAR)?)\b[ \t]*[:.#-]?[ \t]*(?:[A-Z]{1,2}[ \t]*[-.]?[ \t]*[0-9][0-9A-Z.-]{0,12}|[0-9]{1,12}(?:[.-][0-9A-Z]{1,8})?|[A-Z]{1,2}\b)?`)
	reBolTrailingTrap   = regexp.MustCompile(`(?i)\b(?:S[E3]R[I1l][E3]|S[E3]CC[I1l][OÓ0]N|F[O0]L[I1l][O0]|PART[I1l]DA|L[I1l]BR[O0]|C[OÓ0]D[I1l]G[O0]|TR[AÁ]M[I1l]T[E3]|TEL[EÉ3]F(?:[O0]N[O0])?|CEL(?:ULAR)?)\b[ \t]*[:.#-]?[ \t]*$`)
	reBolDateSep        = regexp.MustCompile(`(?i)\b[0-3O]{1,2}[ \t]*[/.-][ \t]*[0-1O]{1,2}[ \t]*[/.-][ \t]*(?:19|20)[0-9O]{2}\b`)
	reBolDateSpacedMeta = regexp.MustCompile(`(?i)\b(?:EM[I1l]S[I1l][OÓ0]N|EXP[I1l]RAC[I1l][OÓ0]N|V[E3]NC[I1l]M[I1l][E3]NT[O0]|VAL[I1l]D[E3]Z|VAL[I1l]D[AO]|V[I1l]G[E3]NC[I1l]A|NAC[I1l]M[I1l][E3]NT[O0]|NAC[I1l]D[O0](?:\s+EL)?)\b[ \t]*[:.#-]?[ \t]*[0-3O]{1,2}[ \t]+[0-1O]{1,2}[ \t]+(?:19|20)[0-9O]{2}\b`)
	reBolAddressHouse   = regexp.MustCompile(`(?i)\b(?:DOMICILIO|DIRECCI[OÓ]N|CALLE|AV\.?|AVENIDA|ZONA|BARRIO|PASAJE)\b[^;\n]{0,40}?\bNRO\.?[ \t]*[0-9]{1,5}\b`)
	reBolDeptExtSet     = regexp.MustCompile(`^(?:LP|LPZ|SC|SCZ|CB|CBA|OR|ORU|PT|PSI|TJ|TJA|CH|CHQ|BE|BN|PD|PND)$`)
	reBolCINumber       = regexp.MustCompile(`(?i)(?:\b(?:N[°º*№'"”’“^~®©ª.:;,-]+|N[o0]\.?|NRO\.?|NR0\.?|M[°º]|Ñ[°º]|H[°º]|C\.?\s*[I1l]\.?)|#|(?:\bN[ \t]+))[:.#-]?[ \t]*([0-9OQDIlLSZGBo]{1,4}(?:(?:[.,][0-9OQDIlLSZGBo]{3}){1,2}|[.,][0-9OQDIlLSZGBo]{4,6}|(?:[ \t][0-9OQDIlLSZGBo]{3,4}){1,2})|[0-9OQDIlLSZGBo]{5,9})(?:[ \t]*([-–—.])[ \t]*([0-9][A-Z]|[0-9A-Z]{1,2})\b|[ \t]+([0-9][A-HJ-NP-Z])\b)?(?:[ \t]+(LP|LPZ|SC|SCZ|CB|CBA|OR|ORU|PT|PSI|TJ|TJA|CH|CHQ|BE|BN|PD|PND)\b)?`)
	reBolCICedulaNum    = regexp.MustCompile(`(?i)\bC[EÉ3]D[UV]LA(?:\s+D[E3]\s+[I1l]D[E3]NT[I1l]DAD)?\b[ \t]*[:.#-]?[ \t]*([0-9OQDIlLSZGBo]{1,4}(?:(?:[.,][0-9OQDIlLSZGBo]{3}){1,2}|[.,][0-9OQDIlLSZGBo]{4,6}|(?:[ \t][0-9OQDIlLSZGBo]{3,4}){1,2})|[0-9OQDIlLSZGBo]{5,9})(?:[ \t]*([-–—.])[ \t]*([0-9][A-Z]|[0-9A-Z]{1,2})\b|[ \t]+([0-9][A-HJ-NP-Z])\b)?(?:[ \t]+(LP|LPZ|SC|SCZ|CB|CBA|OR|ORU|PT|PSI|TJ|TJA|CH|CHQ|BE|BN|PD|PND)\b)?`)
	reBolCIWithExt      = regexp.MustCompile(`(?i)(?:^|[^0-9A-Za-z])([0-9OQDIlLSZGBo]{1,4}(?:(?:[.,][0-9OQDIlLSZGBo]{3}){1,2}|[.,][0-9OQDIlLSZGBo]{4,6}|(?:[ \t][0-9OQDIlLSZGBo]{3,4}){1,2})|[0-9OQDIlLSZGBo]{5,9})(?:[ \t]*([-–—.])[ \t]*([0-9][A-Z]|[0-9A-Z]{1,2})|[ \t]+([0-9][A-HJ-NP-Z]))?[ \t]+(LP|LPZ|SC|SCZ|CB|CBA|OR|ORU|PT|PSI|TJ|TJA|CH|CHQ|BE|BN|PD|PND)\b`)
	reBolCIUnlabeled    = regexp.MustCompile(`(?:^|[^0-9A-Za-z])((?:[0-9OQDIlLSZGBo]{1,4}(?:(?:[.,][0-9OQDIlLSZGBo]{3}){1,2}|[.,][0-9OQDIlLSZGBo]{4,6}|(?:[ \t][0-9OQDIlLSZGBo]{3,4}){1,2})|[0-9OQDIlLSZGBo]{6,8})(?:[ \t]*([-–—.])[ \t]*([0-9][A-Z]|[0-9A-Z]{1,2})|[ \t]+([0-9][A-HJ-NP-Z]))?)(?:[^0-9A-Za-z]|$)`)
	reBolMRZLine1Prefix = regexp.MustCompile(`(?:(?:I[D<0O]|1[D<0O]|LD)(?:BOL|B0L|8OL|80L)[<]{0,2}([0-9A-Z<]{6,25})|(?:^|[^A-Z0-9])(?:I|D|1)?(?:BOL|B0L|8OL|80L)[<]{0,2}([0-9OQDILSZB][0-9A-Z<]{5,24}))`)
)

var (
	reExplicitLabelEnd  = regexp.MustCompile(`(?i)(?:\b(?:C[EÉ3]D[UV]LA(?:\s+D[E3]\s+[I1l]D[E3]NT[I1l]DAD)?|N[°º*№'"”’“^~®©ª.:;-]+|N[o0]\.?|NRO\.?|NR0\.?|M[°º]|Ñ[°º]|C\.?\s*[I1l]\.?)|#)[ \t]*[:.#-]?[ \t]*$`)
	reBolDateMarkerLine = regexp.MustCompile(`(?i)\b(?:EM[I1l]S[I1l][OÓ0]N|EXP[I1l]RAC[I1l][OÓ0]N|V[E3]NC[I1l]M[I1l][E3]NT[O0]|VAL[I1l]D[E3]Z|VAL[I1l]D[AO]|V[I1l]G[E3]NC[I1l]A|NAC[I1l]M[I1l][E3]NT[O0]|NAC[I1l]D[O0])\b`)
	reBolDomicileLine   = regexp.MustCompile(`(?i)\b(?:DOMICILIO|DIRECCI[OÓ]N|CALLE|AV\.?|AVENIDA|ZONA|BARRIO)\b`)
	reBolHeaderAnchor   = regexp.MustCompile(`(?i)\b(?:C[EÉ3]D[UV]LA|S[E3]G[I1l]P|B[O0]L[I1l]V[I1l]A|PLUR[I1l]NAC)\b`)
	reDocDash           = regexp.MustCompile(`\s*-\s*`)
	reDocDotComp        = regexp.MustCompile(`([0-9]{5,9})\.([0-9][A-Z])\b`)
	reDocWithComp       = regexp.MustCompile(`^([0-9]+)-([0-9A-Z]{1,2})$`)
	reDocComp           = regexp.MustCompile(`^[0-9][A-HJ-NP-Z]$`)
)

func stripNonCINoise(line string) string {
	s := reBolTrapClause.ReplaceAllString(line, " ")
	s = reBolDateSep.ReplaceAllString(s, " ")
	s = reBolDateSpacedMeta.ReplaceAllString(s, " ")
	s = reBolAddressHouse.ReplaceAllString(s, " ")
	return s
}

func tryFixCIDigits(raw string) (string, bool) {
	var b strings.Builder
	realDigits := 0
	total := 0
	for _, r := range raw {
		if r == '.' || r == ',' || r == ' ' || r == '\t' {
			continue
		}
		total++
		if r >= '0' && r <= '9' {
			realDigits++
			b.WriteRune(r)
			continue
		}
		switch r {
		case 'O', 'o', 'Q', 'D':
			b.WriteByte('0')
		case 'I', 'l', 'L', '|':
			b.WriteByte('1')
		case 'Z':
			b.WriteByte('2')
		case 'S':
			b.WriteByte('5')
		case 'G':
			b.WriteByte('6')
		case 'B':
			b.WriteByte('8')
		default:
			return "", false
		}
	}
	out := b.String()
	if total == 0 || realDigits < 4 || total-realDigits > 2 || realDigits*2 < total {
		return "", false
	}
	if strings.HasPrefix(out, "00") {
		return "", false
	}
	return out, true
}

func formatValidatedCI(rawNum, sep, compDash, compSpace, ext string, minDigits, maxDigits int, allowLeadingZero bool) string {
	digits, ok := tryFixCIDigits(rawNum)
	if !ok {
		return ""
	}
	if len(digits) < minDigits || len(digits) > maxDigits {
		return ""
	}
	if !allowLeadingZero && digits[0] == '0' {
		return ""
	}
	comp := strings.ToUpper(strings.TrimSpace(compDash))
	if comp == "" {
		comp = strings.ToUpper(strings.TrimSpace(compSpace))
	} else if sep == "." {
		if len(comp) != 2 || comp[0] < '0' || comp[0] > '9' || comp[1] < 'A' || comp[1] > 'Z' {
			comp = ""
		}
	}
	extClean := strings.ToUpper(strings.TrimSpace(ext))
	if comp != "" && extClean == "" && reBolDeptExtSet.MatchString(comp) {
		extClean = comp
		comp = ""
	}
	res := digits
	if comp != "" {
		res += "-" + comp
	}
	if extClean != "" {
		res += " " + extClean
	}
	return res
}

func isLikelyDDMMYYYY(digits string) bool {
	if len(digits) != 8 {
		return false
	}
	dd := (int(digits[0]-'0') * 10) + int(digits[1]-'0')
	mm := (int(digits[2]-'0') * 10) + int(digits[3]-'0')
	yyyy := (int(digits[4]-'0')*1000 + int(digits[5]-'0')*100 + int(digits[6]-'0')*10 + int(digits[7]-'0'))
	return dd >= 1 && dd <= 31 && mm >= 1 && mm <= 12 && yyyy >= 1920 && yyyy <= 2035
}

func extractUnlabeledNumPart(fullMatch, sep, compDash, compSpace string) string {
	numPart := fullMatch
	if compDash != "" {
		if sep == "." {
			if idx := strings.LastIndex(fullMatch, "."+compDash); idx > 0 {
				return fullMatch[:idx]
			}
		}
		if idx := strings.IndexAny(fullMatch, "-–—"); idx > 0 {
			return fullMatch[:idx]
		}
	}
	if compSpace != "" {
		if spIdx := strings.LastIndex(fullMatch, compSpace); spIdx > 0 {
			return strings.TrimSpace(fullMatch[:spIdx])
		}
	}
	return numPart
}

// ExtractBoliviaDocumentNumber extrae el número de C.I. boliviana evitando confundirlo con SERIE, SECCION o fechas.
func ExtractBoliviaDocumentNumber(lines []string, fullText string) string {
	cleanLines := make([]string, len(lines))
	trapFollows := make([]bool, len(lines))
	for i, line := range lines {
		cleanLines[i] = stripNonCINoise(line)
		if i+1 < len(lines) && reBolTrailingTrap.MatchString(line) {
			trapFollows[i+1] = true
		}
	}

	// 1. Etiqueta explícita N° / No. / Nro / C.I. / CEDULA DE IDENTIDAD en líneas limpiadas
	for i, cl := range cleanLines {
		if m := reBolCINumber.FindStringSubmatch(cl); m != nil {
			if cand := formatValidatedCI(m[1], m[2], m[3], m[4], m[5], 5, 9, false); cand != "" {
				return cand
			}
		}
		if m := reBolCICedulaNum.FindStringSubmatch(cl); m != nil {
			if cand := formatValidatedCI(m[1], m[2], m[3], m[4], m[5], 5, 9, false); cand != "" {
				return cand
			}
		}
		if reExplicitLabelEnd.MatchString(cl) {
			for offset := 1; offset <= 2 && i+offset < len(cleanLines); offset++ {
				next := cleanLines[i+offset]
				if strings.TrimSpace(next) == "" {
					continue
				}
				if m := reBolCIWithExt.FindStringSubmatch(next); m != nil {
					if cand := formatValidatedCI(m[1], m[2], m[3], m[4], m[5], 5, 9, false); cand != "" {
						return cand
					}
				}
				if m := reBolCIUnlabeled.FindStringSubmatch(next); m != nil {
					rawNum := extractUnlabeledNumPart(m[1], m[2], m[3], m[4])
					if cand := formatValidatedCI(rawNum, m[2], m[3], m[4], "", 5, 9, false); cand != "" {
						return cand
					}
				}
				break
			}
		}
	}

	// 2. Número con sigla de departamento boliviano (ej. "8392011 LP", "8.392.011-1A SC", "684120 CB")
	for _, cl := range cleanLines {
		if m := reBolCIWithExt.FindStringSubmatch(cl); m != nil {
			if cand := formatValidatedCI(m[1], m[2], m[3], m[4], m[5], 5, 9, false); cand != "" {
				return cand
			}
		}
	}

	// 3. Fallback con etiqueta explícita a través de saltos de línea
	cleanFull := strings.Join(cleanLines, "\n")
	if m := reBolCINumber.FindStringSubmatch(cleanFull); m != nil {
		if cand := formatValidatedCI(m[1], m[2], m[3], m[4], m[5], 5, 9, false); cand != "" {
			return cand
		}
	}
	if m := reBolCICedulaNum.FindStringSubmatch(cleanFull); m != nil {
		if cand := formatValidatedCI(m[1], m[2], m[3], m[4], m[5], 5, 9, false); cand != "" {
			return cand
		}
	}

	// 4. Candidato numérico sin etiqueta ni extensión (SEGIP Nueva / Bicentenario 6-8 dígitos, incluso compartiendo línea con fechas/etiquetas)
	bestScore := -1
	bestDoc := ""
	for i, cl := range cleanLines {
		if trapFollows[i] && len(strings.Fields(cl)) <= 2 {
			continue
		}
		hasDateMeta := reBolDateMarkerLine.MatchString(lines[i])
		hasDomicile := reBolDomicileLine.MatchString(lines[i])
		hasHeader := reBolHeaderAnchor.MatchString(lines[i])
		matches := reBolCIUnlabeled.FindAllStringSubmatchIndex(cl, -1)
		for _, loc := range matches {
			fullMatch := cl[loc[2]:loc[3]]
			sep := ""
			if loc[4] != -1 {
				sep = cl[loc[4]:loc[5]]
			}
			compDash := ""
			if loc[6] != -1 {
				compDash = cl[loc[6]:loc[7]]
			}
			compSpace := ""
			if loc[8] != -1 {
				compSpace = cl[loc[8]:loc[9]]
			}
			// Extraer solo la parte numérica principal antes del complemento si existe
			numPart := extractUnlabeledNumPart(fullMatch, sep, compDash, compSpace)

			// Evitar recortar un código de barras espacial largo (ej. "123 456 789 012")
			if strings.ContainsAny(numPart, " \t") {
				rest := strings.TrimSpace(cl[loc[3]:])
				if len(rest) > 0 && rest[0] >= '0' && rest[0] <= '9' {
					dCount := len(onlyDigits(numPart))
					if dCount >= 8 {
						continue
					}
				}
			}

			cand := formatValidatedCI(numPart, sep, compDash, compSpace, "", 6, 8, false)
			if cand == "" {
				continue
			}
			digitsOnly := cand
			if dashIdx := strings.IndexByte(cand, '-'); dashIdx != -1 {
				digitsOnly = cand[:dashIdx]
			}
			if hasDateMeta && isLikelyDDMMYYYY(digitsOnly) {
				continue
			}

			score := 20
			if strings.Contains(cand, "-") {
				score += 30
			}
			leftover := strings.TrimSpace(cl[:loc[2]] + " " + cl[loc[3]:])
			if len(cleanAlnum(leftover)) <= 3 {
				score += 15
			}
			if i <= 6 || hasHeader {
				score += 12
			}
			if len(digitsOnly) == 7 || len(digitsOnly) == 8 {
				score += 8
			} else if len(digitsOnly) == 6 {
				score += 4
			}
			if hasDomicile {
				score -= 25
			}
			if hasDateMeta {
				score -= 15
			}
			if score > bestScore {
				bestScore = score
				bestDoc = cand
			}
		}
	}
	if bestScore > 0 {
		return bestDoc
	}
	return ""
}

func normalizeDocNumberMatch(raw string) string {
	s := strings.ToUpper(strings.TrimSpace(raw))
	s = strings.NewReplacer("–", "-", "—", "-", "−", "-").Replace(s)
	s = reDocDash.ReplaceAllString(s, "-")
	// Convertir punto previo a complemento tipo ".1B" en "-1B"
	s = reDocDotComp.ReplaceAllString(s, "$1-$2")
	parts := strings.Fields(s)
	if len(parts) == 0 {
		return ""
	}

	var numBuf strings.Builder
	idx := 0
	for idx < len(parts) {
		p := strings.ReplaceAll(strings.ReplaceAll(parts[idx], ".", ""), ",", "")
		if comp := reDocWithComp.FindStringSubmatch(p); comp != nil {
			if numBuf.Len() == 0 {
				if fixed, ok := tryFixCIDigits(comp[1]); ok {
					numBuf.WriteString(fixed + "-" + comp[2])
					idx++
					break
				}
			}
			break
		}
		if fixed, ok := tryFixCIDigits(p); ok {
			if numBuf.Len() > 0 {
				curLen := len(onlyDigits(numBuf.String()))
				if strings.Contains(numBuf.String(), "-") || curLen >= 6 || curLen+len(fixed) > 8 || (len(fixed) != 3 && len(fixed) != 4) {
					break
				}
			}
			numBuf.WriteString(fixed)
			idx++
			continue
		}
		if numBuf.Len() > 0 && len(onlyDigits(numBuf.String())) >= 5 && !strings.Contains(numBuf.String(), "-") && reDocComp.MatchString(p) {
			numBuf.WriteString("-" + p)
			idx++
		}
		break
	}
	if numBuf.Len() == 0 {
		clean := strings.ReplaceAll(strings.ReplaceAll(parts[0], ".", ""), ",", "")
		return strings.Join(append([]string{clean}, parts[1:]...), " ")
	}
	rest := parts[idx:]
	if len(rest) > 0 {
		extCand := strings.ReplaceAll(rest[0], ".", "")
		if reBolDeptExtSet.MatchString(extCand) {
			return strings.TrimSpace(numBuf.String() + " " + extCand)
		}
	}
	return numBuf.String()
}

// IdentifyAndParseBoliviaDocument ejecuta el motor especializado para Cédula de Identidad de Bolivia (SEGIP).
func IdentifyAndParseBoliviaDocument(lines []string, fullText string) BoliviaDocumentAnalysis {
	analysis := BoliviaDocumentAnalysis{
		Fields: DocumentFields{
			DocumentType: "CI",
			Nationality:  "Boliviana",
		},
	}

	upFull := strings.ToUpper(fullText)
	compactUp := strings.NewReplacer(" ", "", "\t", "", "«", "<", "»", "<").Replace(upFull)
	hasBolPrefixMRZ := reBolMRZLine1Prefix.MatchString(compactUp) ||
		strings.Contains(upFull, "IDBOL") ||
		strings.Contains(upFull, "1DBOL") ||
		strings.Contains(upFull, "IDB0L") ||
		strings.Contains(upFull, "1DB0L")
	isBol := reBolivia.MatchString(fullText) || hasBolPrefixMRZ || reDoc2.MatchString(fullText)

	// Las ciudades no cuentan como prueba: MURILLO, SUCRE o TRINIDAD también son apellidos o nombres.
	if !isBol && (detectForeignNationality(fullText) != "" || rePassport.MatchString(fullText) || reDNI.MatchString(fullText)) {
		return analysis
	}
	analysis.IsBolivia = true

	// Determinar sub-tipo de Cédula Boliviana
	if hasBolPrefixMRZ {
		analysis.Subtype = "SEGIP_MRZ_IDBOL"
	} else if reBolClassicALabel.MatchString(fullText) || reBolPertenecenA.MatchString(fullText) || reBolRegistrado.MatchString(fullText) || strings.Contains(upFull, "NACIDO EL") {
		analysis.Subtype = "SEGIP_CLASICO"
	} else {
		analysis.Subtype = "SEGIP_NUEVO"
	}

	// 1. Extraer Número de Cédula de Identidad Boliviana
	analysis.Fields.DocumentNumber = ExtractBoliviaDocumentNumber(lines, fullText)

	// 2. Extraer MRZ Boliviano (IDBOL) con validación ICAO 9303 y decodificador tolerante a fallos de '<'
	mrzFields, hasBolMRZ := parseBoliviaIDBOLMRZ(lines)
	if hasBolMRZ {
		analysis.Subtype = "SEGIP_MRZ_IDBOL"
		if mrzFields.DocumentNumber != "" {
			analysis.Fields.DocumentNumber = mergeDocNumberWithMRZ(mrzFields.DocumentNumber, analysis.Fields.DocumentNumber, true)
		}
		if mrzFields.BirthDate != "" {
			analysis.Fields.BirthDate = mrzFields.BirthDate
		}
		if mrzFields.Gender != "" {
			analysis.Fields.Gender = mrzFields.Gender
		}
		if mrzFields.FullName != "" {
			analysis.Fields.FirstName = mrzFields.FirstName
			analysis.Fields.LastName = mrzFields.LastName
			analysis.Fields.FullName = mrzFields.FullName
			analysis.ExtractionMethod = "MRZ_IDBOL"
			analysis.ConfidenceScore = 98
		}
	}

	// 3. Extraer Nombres y Apellidos del Frente/Reverso con las estrategias SEGIP Bolivia
	if analysis.Fields.FullName == "" {
		first, last, full, method, score := extractBoliviaPersonName(lines)
		if full != "" {
			analysis.Fields.FirstName = first
			analysis.Fields.LastName = last
			analysis.Fields.FullName = full
			analysis.ExtractionMethod = method
			analysis.ConfidenceScore = score
		}
	}

	return analysis
}

func icaoCheckDigit(field string) byte {
	weights := [3]int{7, 3, 1}
	sum := 0
	for i := 0; i < len(field); i++ {
		ch := field[i]
		val := 0
		if ch >= '0' && ch <= '9' {
			val = int(ch - '0')
		} else if ch >= 'A' && ch <= 'Z' {
			val = int(ch-'A') + 10
		}
		sum += val * weights[i%3]
	}
	return byte('0' + (sum % 10))
}

// extractBoliviaMRZDocNumber extrae el número de CI de la carga útil de Línea 1 TD1 (después de IDBOL)
// usando validación matemática del dígito verificador ICAO 9303 (7-3-1 mod 10) para separar el CI de '<' corruptos.
func extractBoliviaMRZDocNumber(payload string) string {
	p := strings.TrimLeft(strings.ToUpper(payload), "<")
	if len(p) < 6 {
		return ""
	}
	limit := len(p)
	if limit > 12 {
		limit = 12
	}
	win := p[:limit]

	isMRZDigitLike := func(ch byte) (byte, bool) {
		if ch >= '0' && ch <= '9' {
			return ch, true
		}
		switch ch {
		case 'O', 'Q', 'D':
			return '0', true
		case 'I', 'L', '|':
			return '1', true
		case 'Z':
			return '2', true
		case 'S':
			return '5', true
		case 'B':
			return '8', true
		default:
			return 0, false
		}
	}
	isFillerLike := func(ch byte) bool {
		return ch == '<' || ch == 'K' || ch == 'C' || ch == 'X' || ch == 'E' || ch == '(' || ch == ')'
	}

	// Extraer bloque inicial de posibles dígitos antes del primer '<' o relleno no-dígito
	var rawLead strings.Builder
	firstSepIdx := len(win)
	for i := 0; i < len(win); i++ {
		if d, ok := isMRZDigitLike(win[i]); ok {
			rawLead.WriteByte(d)
		} else {
			firstSepIdx = i
			break
		}
	}
	leadDigits := rawLead.String()

	// Verificar si existe un dígito verificador después del separador (o pegado justo antes de '<<<')
	hasPostSepCheck := false
	for i := firstSepIdx; i < len(win); i++ {
		if !isFillerLike(win[i]) {
			if _, ok := isMRZDigitLike(win[i]); ok {
				hasPostSepCheck = true
			}
			break
		}
	}

	// 1. Búsqueda guiada por check digit ICAO 9303 (pesos 7-3-1 mod 10)
	type mrzCand struct {
		digits string
		score  int
	}
	var best mrzCand
	for cIdx := 6; cIdx < len(win); cIdx++ {
		chkDigit, okChk := isMRZDigitLike(win[cIdx])
		if !okChk {
			continue
		}
		// Si ya hay un dígito después de '<' (ej. "8392011<<4"), no tratar un dígito antes de '<' como check digit pegado
		if cIdx < firstSepIdx && hasPostSepCheck {
			continue
		}
		// Si está dentro de dígitos sin separador posterior, solo válido si justo después viene '<' (o fin)
		if cIdx < firstSepIdx && cIdx+1 < len(win) && win[cIdx+1] != '<' && !isFillerLike(win[cIdx+1]) {
			continue
		}

		// Construir prefijo numérico hasta cIdx (cortando en el primer separador real si los hay, o probando recortar relleno leído como L/1)
		var segDigits strings.Builder
		hitSep := false
		allTrailFillers := true
		for j := 0; j < cIdx; j++ {
			if !hitSep {
				if d, ok := isMRZDigitLike(win[j]); ok {
					segDigits.WriteByte(d)
					continue
				}
				hitSep = true
			}
			if !isFillerLike(win[j]) {
				allTrailFillers = false
			}
		}
		candBase := segDigits.String()
		if len(candBase) < 5 {
			continue
		}

		// Probar longitud exacta (si len <= 9) y también recortar 1..2 caracteres finales por si '<' fue leído como 'L'/'1'/'7'
		maxTrim := 2
		if len(candBase)-maxTrim < 6 {
			maxTrim = len(candBase) - 6
			if maxTrim < 0 {
				maxTrim = 0
			}
		}
		for trim := 0; trim <= maxTrim; trim++ {
			sub := candBase[:len(candBase)-trim]
			if len(sub) < 5 || len(sub) > 9 {
				continue
			}
			if icaoCheckDigit(sub) == chkDigit {
				score := 50
				if cIdx == 9 {
					score += 30
				} else if cIdx == 8 {
					score += 15
				}
				if trim == 0 && allTrailFillers {
					score += 25
				} else if trim == 1 && (win[len(sub)] == 'L' || win[len(sub)] == 'I' || win[len(sub)] == '1') {
					score += 15
				} else if trim > 0 {
					score += 5 - trim*3
				}
				if len(sub) >= 6 && len(sub) <= 8 {
					score += 10
				}
				if score > best.score {
					best = mrzCand{digits: sub, score: score}
				}
			}
		}
	}
	if best.digits != "" {
		return best.digits
	}

	// 2. Respaldo (ej. tests sintéticos o check digit dañado): usar bloque numérico antes del separador '<' / relleno
	if len(leadDigits) >= 5 && len(leadDigits) <= 9 {
		// Si no hay ningún dígito check después de '<', y son 9 dígitos y el último podría ser check digit, preferir 6-8 solo si validó arriba
		return leadDigits
	}
	if len(leadDigits) > 9 {
		return leadDigits[:8]
	}
	return ""
}

// parseBoliviaIDBOLMRZ decodifica específicamente la zona MRZ de 3 líneas de los carnets de Bolivia (IDBOL),
// corrigiendo errores donde el OCR confunde '<' con 'K', 'C', 'L', o lee un solo '<' en vez de '<<'.
func parseBoliviaIDBOLMRZ(lines []string) (DocumentFields, bool) {
	var out DocumentFields
	detected := false

	replacer := strings.NewReplacer(" ", "", "\t", "", "«", "<", "»", "<", "‹", "<", "›", "<")
	for _, rawLine := range lines {
		norm := replacer.Replace(strings.ToUpper(rawLine))
		if len(norm) < 14 {
			continue
		}

		// Línea 1: IDBOL8392011<<4<<<<<<<<<<<<<<< (o sin ID inicial: BOL12456789<0<<<<)
		if m := reBolMRZLine1Prefix.FindStringSubmatch(norm); m != nil {
			payload := firstNonEmpty(m[1], m[2])
			doc := extractBoliviaMRZDocNumber(payload)
			if len(doc) >= 5 && len(doc) <= 9 {
				detected = true
				out.DocumentType = "CI"
				out.Nationality = "Boliviana"
				out.DocumentNumber = doc
				continue
			}
		}

		// Línea 2: 9205148M3011205BOL<<<<<<<<<<<6
		if m := reTD1Line2.FindStringSubmatch(norm); m != nil {
			nat := fixMRZLetters(m[4])
			if nat == "BOL" || countryCodeMap[nat] != "" {
				detected = true
				if bDate := parseMRZDate(m[1]); bDate != "" {
					out.BirthDate = bDate
				}
				if m[2] == "M" || m[2] == "F" {
					out.Gender = m[2]
				}
				continue
			}
		}

		// Línea 3: APELLIDO1<APELLIDO2<<NOMBRE1<NOMBRE2<<<<<<
		// Nunca tratar Línea 1 ni Línea 2 (con >=4 dígitos reales o patrón BOL<<) como nombre.
		digitCount := len(onlyDigits(norm))
		if strings.Contains(norm, "<") &&
			!strings.Contains(norm, "IDBOL") &&
			!strings.Contains(norm, "1DBOL") &&
			!strings.Contains(norm, "IDB0L") &&
			!strings.Contains(norm, "BOL<<") &&
			!strings.HasPrefix(norm, "ID") &&
			!strings.HasPrefix(norm, "1D") &&
			!strings.HasPrefix(norm, "I<") &&
			!strings.HasPrefix(norm, "P<") &&
			digitCount <= 3 &&
			!reHas4Digit.MatchString(norm) {
			first, last, full := parseBoliviaMRZNameLine(norm)
			if len(full) >= 5 {
				detected = true
				out.FirstName = first
				out.LastName = last
				out.FullName = full
			}
		}
	}

	return out, detected
}

func safePrefix(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n]
}

// parseBoliviaMRZNameLine reconstruye Nombres y Apellidos de la 3ra línea MRZ de Bolivia:
// Soporta tanto "ROJAS<MAMANI<<MIJAEL<<<<<<" como lecturas degradadas "ROJAS<MAMANI<MIJAEL<<<<<<"
// y limpia sufijos 'KKK' o 'LLL' producidos cuando el OCR confunde '<<<' al final del nombre.
func parseBoliviaMRZNameLine(mrzLine string) (firstName, lastName, fullName string) {
	fixed := fixMRZLetters(mrzLine)
	var b strings.Builder
	for _, r := range fixed {
		if (r >= 'A' && r <= 'Z') || r == '<' {
			b.WriteRune(r)
		}
	}
	clean := strings.Trim(b.String(), "<")
	if clean == "" {
		return "", "", ""
	}

	// Caso A: Separador estándar '<<' entre bloque de apellidos y bloque de nombres
	if strings.Contains(clean, "<<") {
		parts := strings.Split(clean, "<<")
		rawSurnames := splitAndCleanMRZTokens(parts[0], true)
		var rawGiven []string
		for _, p := range parts[1:] {
			rawGiven = append(rawGiven, splitAndCleanMRZTokens(p, true)...)
		}
		if len(rawSurnames) > 0 && len(rawGiven) > 0 {
			last := toTitleCase(strings.Join(rawSurnames, " "))
			first := toTitleCase(strings.Join(rawGiven, " "))
			return first, last, strings.TrimSpace(first + " " + last)
		}
	}

	// Caso B: El OCR leyó solo un '<' entre apellidos y nombres (ej. "ROJAS<MAMANI<MIJAEL")
	tokens := splitAndCleanMRZTokens(clean, false)
	if len(tokens) < 2 {
		return "", "", ""
	}
	first, last := splitBoliviaTokensIntoFirstAndLast(tokens, true)
	if first == "" && last == "" {
		return "", "", ""
	}
	full := strings.TrimSpace(first + " " + last)
	return first, last, full
}

// splitAndCleanMRZTokens separa un tramo de la línea de nombres. El relleno "<<<" del final se lee a veces como
// "KKK", "LLL" o "CCC" pegado a la última palabra; las demás no se recortan (MITCHELL, RUSSELL).
// intact indica que se leyó el separador "<<": la línea es de nombres y valen palabras sin vocales (NG, LYNN).
func splitAndCleanMRZTokens(segment string, intact bool) []string {
	rawTokens := strings.FieldsFunc(segment, func(r rune) bool { return r == '<' })
	var out []string
	for i, t := range rawTokens {
		if i == len(rawTokens)-1 {
			t = trimMRZFiller(t)
		}
		if len(t) < 2 || strings.Trim(t, "KLCX") == "" || isForbiddenOrHeaderToken(t) || (!intact && !hasSpanishVowel(t)) {
			continue
		}
		out = append(out, t)
	}
	return out
}

func trimMRZFiller(t string) string {
	if len(t) <= 3 || knownName(t) {
		return t
	}
	last := t[len(t)-1]
	if last != 'K' && last != 'L' && last != 'C' {
		return t
	}
	trimmed := strings.TrimRight(t, string(last))
	switch run := len(t) - len(trimmed); {
	case run >= 3, run == 2 && (last != 'L' || knownName(trimmed)), run == 1 && len(t) > 4 && knownName(trimmed):
		return trimmed
	}
	return t
}

var (
	reEnglishSurname = regexp.MustCompile(`(?i)\b(?:SURNAMES?|LAST\s+NAMES?|FAMILY\s+NAMES?)\b`)
	reEnglishGiven   = regexp.MustCompile(`(?i)\b(?:GIVEN|FIRST)\s+NAMES?\b`)
	// Lugares que también son apellidos o nombres: en una línea sin etiqueta son el lugar de nacimiento.
	rePlaceName = regexp.MustCompile(`(?i)(^|[^\p{L}])(LA\s+PAZ|SANTA\s+CRUZ|EL\s+ALTO|COCHABAMBA|ORURO|POTOS[IÍ]|TARIJA|CHUQUISACA|BENI|PANDO)($|[^\p{L}])`)
)

// translateNameLabels convierte las etiquetas en inglés en las que ya se reconocen. En las bilingües no hace falta.
func translateNameLabels(lines []string) []string {
	out := make([]string, len(lines))
	for i, l := range lines {
		if !isAnyBoliviaLabelLine(l) {
			l = reEnglishSurname.ReplaceAllString(reEnglishGiven.ReplaceAllString(l, "NOMBRES"), "APELLIDOS")
		}
		out[i] = l
	}
	return out
}

// extractBoliviaPersonName aplica estrategias en cascada específicas para el Carnet de Bolivia (SEGIP).
func extractBoliviaPersonName(lines []string) (firstName, lastName, fullName, method string, score int) {
	var givenNames, surnames, firstSurname, secondSurname string
	givenIdx := -1
	surnameIdx := -1
	lines = translateNameLabels(lines)

	// helper que busca el valor en la misma línea o hasta 2 líneas hacia abajo.
	// NO aborta si la línea siguiente tiene columnas derechas (ej. "MIJAEL   14/05/1992" o "ROJAS MAMANI   EMISION: 10/11/2023");
	// solo corta si la línea COMIENZA con otra etiqueta/cabecera o no produce tokens limpios antes de la columna derecha.
	findValueAfterLabel := func(inline string, currentIdx int, maxWords int) (string, int) {
		val := sanitizeBoliviaNameTokens(inline, maxWords, false)
		if len(val) >= 2 {
			return val, currentIdx
		}
		for offset := 1; offset <= 2; offset++ {
			nextIdx := currentIdx + offset
			if nextIdx >= len(lines) {
				break
			}
			candLine := lines[nextIdx]
			if isPureBoliviaLabelLine(candLine) || reBolStartsMetaLine.MatchString(candLine) || reBolHeaderLine.MatchString(candLine) || reBolFirmaTitular.MatchString(candLine) {
				break
			}
			val = sanitizeBoliviaNameTokens(candLine, maxWords, false)
			if len(val) >= 2 {
				return val, nextIdx
			}
		}
		return "", -1
	}

	// ESTRATEGIA 1: Etiquetas SEGIP (NOMBRES, APELLIDOS, PRIMER APELLIDO, SEGUNDO APELLIDO)
	for i, line := range lines {
		// Caso especial SEGIP: "NOMBRES   APELLIDOS" en la misma fila de cabecera
		if reBolNombresLabel.MatchString(line) && reBolApellidosLabel.MatchString(line) && givenNames == "" && surnames == "" {
			if mN := reBolNombresLabel.FindStringSubmatch(line); mN != nil {
				// Si hay valores inline en la misma línea, los regex individuales los separarán abajo
				if sanitizeBoliviaNameTokens(mN[1], 3, false) == "" && i+1 < len(lines) {
					nextCand := sanitizeBoliviaNameTokens(lines[i+1], 4, false)
					if words := joinParticles(strings.Fields(nextCand)); len(words) >= 2 {
						first, last := splitBoliviaTokensIntoFirstAndLast(words, false)
						if first != "" && last != "" {
							return first, last, strings.TrimSpace(first + " " + last), "ETIQUETAS_SEGIP", 94
						}
					}
				}
			}
		}

		if reBothApellidoHeaders.MatchString(line) && surnames == "" {
			if val, idx := findValueAfterLabel("", i, 3); val != "" {
				surnames = val
				surnameIdx = idx
			}
			continue
		}

		if m := reBolNombresLabel.FindStringSubmatch(line); m != nil && givenNames == "" {
			if val, idx := findValueAfterLabel(m[1], i, 4); val != "" {
				givenNames = val
				givenIdx = idx
			}
		}

		if m := reBolPrimerApLabel.FindStringSubmatch(line); m != nil && firstSurname == "" {
			if val, idx := findValueAfterLabel(m[1], i, 2); val != "" {
				firstSurname = val
				surnameIdx = idx
			}
		}

		if m := reBolSegundoApLabel.FindStringSubmatch(line); m != nil && secondSurname == "" {
			if val, _ := findValueAfterLabel(m[1], i, 2); val != "" {
				secondSurname = val
			}
		}

		if !reBolPrimerApLabel.MatchString(line) && !reBolSegundoApLabel.MatchString(line) {
			if m := reBolApellidosLabel.FindStringSubmatch(line); m != nil && surnames == "" {
				if val, idx := findValueAfterLabel(m[1], i, 3); val != "" {
					surnames = val
					surnameIdx = idx
				}
			}
		}
	}

	combinedSurnames := strings.TrimSpace(firstSurname + " " + secondSurname)
	if combinedSurnames == "" {
		combinedSurnames = surnames
	}
	if strings.EqualFold(givenNames, combinedSurnames) {
		combinedSurnames = ""
	}

	// Si encontró NOMBRES por etiqueta pero la etiqueta APELLIDOS se borró, buscar en las líneas vecinas
	if givenNames != "" && combinedSurnames == "" && givenIdx >= 0 {
		for _, candIdx := range []int{givenIdx + 1, givenIdx + 2, givenIdx - 1} {
			if candIdx >= 0 && candIdx < len(lines) && candIdx != givenIdx {
				raw := lines[candIdx]
				if !isPureBoliviaLabelLine(raw) && !reBolStartsMetaLine.MatchString(raw) && !reBolHeaderLine.MatchString(raw) && !reBolFirmaTitular.MatchString(raw) && !reDoc3.MatchString(raw) {
					cand := sanitizeBoliviaNameTokens(raw, 3, true)
					if cand != "" && !strings.EqualFold(cand, givenNames) {
						combinedSurnames = cand
						break
					}
				}
			}
		}
	}

	// Y si encontró APELLIDOS por etiqueta pero la etiqueta NOMBRES se borró, buscar en las líneas vecinas
	if combinedSurnames != "" && givenNames == "" && surnameIdx >= 0 {
		for _, candIdx := range []int{surnameIdx - 1, surnameIdx - 2, surnameIdx + 1} {
			if candIdx >= 0 && candIdx < len(lines) && candIdx != surnameIdx {
				raw := lines[candIdx]
				if !isPureBoliviaLabelLine(raw) && !reBolStartsMetaLine.MatchString(raw) && !reBolHeaderLine.MatchString(raw) && !reBolFirmaTitular.MatchString(raw) && !reDoc3.MatchString(raw) {
					cand := sanitizeBoliviaNameTokens(raw, 3, true)
					if cand != "" && !strings.EqualFold(cand, combinedSurnames) {
						givenNames = cand
						break
					}
				}
			}
		}
	}

	if givenNames != "" && combinedSurnames != "" {
		first := toTitleCase(givenNames)
		last := toTitleCase(combinedSurnames)
		return first, last, strings.TrimSpace(first + " " + last), "ETIQUETAS_SEGIP", 95
	}

	// ESTRATEGIA 2: Carnet Clásico de Bolivia ("A: ...", "PERTENECEN A: ...", "REGISTRADO: ...")
	// La misma línea se lee en varias pasadas: gana la que tiene más nombres y apellidos conocidos
	// ("ATT, JUAN CARLOS FLORES CONDOR!" frente a "JUAN CARLOS FLORES CONDORI").
	var holder []string
	holderScore := -1.0
	for i, line := range lines {
		if m := reBolPertenecenA.FindStringSubmatch(line); m != nil {
			cand, _ := findValueAfterLabel(m[1], i, 5)
			if words := joinParticles(strings.Fields(cand)); len(words) >= 2 {
				if score := knownNameShare(words); score > holderScore {
					holder, holderScore = words, score
				}
			}
		}
	}
	if holder != nil {
		first, last := splitBoliviaTokensIntoFirstAndLast(holder, false)
		return first, last, strings.TrimSpace(first + " " + last), "TITULAR_CLASICO_A", 93
	}
	// "A:" suelto va después: una mancha al margen también se lee como "a"
	for i, line := range lines {
		if m := reBolClassicALabel.FindStringSubmatch(line); m != nil {
			cand, _ := findValueAfterLabel(m[1], i, 5)
			if words := joinParticles(strings.Fields(cand)); len(words) >= 2 {
				first, last := splitBoliviaTokensIntoFirstAndLast(words, false)
				return first, last, strings.TrimSpace(first + " " + last), "TITULAR_CLASICO_A", 92
			}
		}
		if m := reBolRegistrado.FindStringSubmatch(line); m != nil {
			cand, _ := findValueAfterLabel(m[1], i, 5)
			if words := joinParticles(strings.Fields(cand)); len(words) >= 2 {
				first, last := splitBoliviaTokensIntoFirstAndLast(words, false)
				return first, last, strings.TrimSpace(first + " " + last), "TITULAR_REGISTRADO", 92
			}
		}
	}

	// ESTRATEGIA 3: Ventana Estructural y Clasificador Antroponímico de Bolivia (sin etiquetas)
	// Ubicar anclas de zona de nombre (después de CEDULA/N° y antes de FIRMA/NACIMIENTO/OCUPACION)
	docLineIdx := -1
	endZoneIdx := len(lines)
	for i, l := range lines {
		if docLineIdx == -1 && (reBolCINumber.MatchString(l) || reBolCIWithExt.MatchString(l) || strings.Contains(strings.ToUpper(l), "CEDULA") || strings.Contains(strings.ToUpper(l), "CÉDULA")) {
			docLineIdx = i
		}
		if reBolFirmaTitular.MatchString(l) || strings.Contains(strings.ToUpper(l), "NACIDO EL") {
			if i < endZoneIdx && i > 1 {
				endZoneIdx = i
			}
		}
	}

	type candidateLine struct {
		idx        int
		text       string
		words      []string
		firstScore int
		lastScore  int
		totalScore int
	}

	var candidates []candidateLine
	for i, line := range lines {
		if reBolHeaderLine.MatchString(line) || isPureBoliviaLabelLine(line) || reBolFirmaTitular.MatchString(line) {
			continue
		}
		if reBolStartsMetaLine.MatchString(line) || reBolAddressLine.MatchString(line) || reBolSerieLine.MatchString(line) {
			continue
		}
		if reTextDate.MatchString(line) || reDoc1.MatchString(line) || reDoc2.MatchString(line) {
			continue
		}
		if strings.Contains(line, "<<") || strings.Contains(strings.ToUpper(line), "IDBOL") || strings.Contains(strings.ToUpper(line), "1DBOL") {
			continue
		}
		// Si la línea es solo un número o fecha pura sin letras previas
		if reAnyDate.MatchString(strings.TrimSpace(line)) && sanitizeBoliviaNameTokens(line, 4, true) == "" {
			continue
		}

		if rePlaceName.MatchString(line) {
			if strings.Contains(line, "-") { // "LA PAZ - MURILLO - LA PAZ"
				continue
			}
			line = rePlaceName.ReplaceAllString(line, "$1 $3")
		}
		clean := sanitizeBoliviaNameTokens(line, 4, true)
		words := joinParticles(strings.Fields(clean))
		if len(words) == 0 || len(words) > 4 {
			continue
		}

		fScore, lScore := scoreBoliviaPersonWords(words)
		if fScore > 0 || lScore > 0 || (len(words) >= 2 && len(words) <= 4 && allWordsLookLikeSpanishNames(words)) || (len(words) == 1 && len([]rune(words[0])) >= 4 && allWordsLookLikeSpanishNames(words)) {
			zoneBonus := 0
			if docLineIdx >= 0 && i > docLineIdx && i < endZoneIdx {
				zoneBonus = 8
			}
			candidates = append(candidates, candidateLine{
				idx:        i,
				text:       clean,
				words:      words,
				firstScore: fScore,
				lastScore:  lScore,
				totalScore: fScore + lScore + len(words)*3 + zoneBonus,
			})
		}
	}

	// Si hay una sola línea candidata con 2-4 palabras
	if len(candidates) == 1 && len(candidates[0].words) >= 2 {
		first, last := splitBoliviaTokensIntoFirstAndLast(candidates[0].words, false)
		return first, last, strings.TrimSpace(first + " " + last), "VENTANA_ESTRUCTURAL_BOLIVIA", 88
	}

	// Elegir primero si una sola línea tiene >= 3 palabras con nombre Y apellido conocidos y el mayor puntaje
	bestSingleIdx := -1
	bestSingleScore := 0
	for idx, c := range candidates {
		if len(c.words) >= 3 && c.firstScore > 0 && c.lastScore > 0 && c.totalScore > bestSingleScore {
			bestSingleScore = c.totalScore
			bestSingleIdx = idx
		}
	}

	// Buscar el mejor par adyacente (gap de líneas <= 3) y mejor triplete adyacente
	bestPairScore := -1
	bestPairA, bestPairB := -1, -1
	for i := 0; i < len(candidates); i++ {
		for j := i + 1; j < len(candidates); j++ {
			gap := candidates[j].idx - candidates[i].idx
			if gap > 3 {
				continue
			}
			pairScore := candidates[i].totalScore + candidates[j].totalScore
			if gap == 1 {
				pairScore += 10
			} else if gap == 2 {
				pairScore += 5
			}
			if (candidates[i].firstScore > 0 && candidates[j].lastScore > 0) || (candidates[i].lastScore > 0 && candidates[j].firstScore > 0) {
				pairScore += 12
			}
			if pairScore > bestPairScore {
				bestPairScore = pairScore
				bestPairA, bestPairB = i, j
			}
		}
	}

	// Verificar triplete de 1-1-1/2 palabras consecutivas (PRIMER APELLIDO / SEGUNDO APELLIDO / NOMBRES o viceversa)
	if len(candidates) >= 3 {
		for i := 0; i+2 < len(candidates); i++ {
			c0, c1, c2 := candidates[i], candidates[i+1], candidates[i+2]
			if c2.idx-c0.idx <= 4 && len(c0.words) == 1 && len(c1.words) == 1 && len(c2.words) >= 1 {
				tripleScore := c0.totalScore + c1.totalScore + c2.totalScore + 10
				if tripleScore >= bestPairScore && tripleScore >= bestSingleScore {
					if c0.firstScore > c0.lastScore && c2.lastScore >= c2.firstScore {
						first := toTitleCase(c0.text)
						last := toTitleCase(c1.text + " " + c2.text)
						return first, last, strings.TrimSpace(first + " " + last), "VENTANA_ESTRUCTURAL_BOLIVIA", 90
					}
					if c2.firstScore >= c2.lastScore && (c0.lastScore > 0 || c1.lastScore > 0) {
						first := toTitleCase(c2.text)
						last := toTitleCase(c0.text + " " + c1.text)
						return first, last, strings.TrimSpace(first + " " + last), "VENTANA_ESTRUCTURAL_BOLIVIA", 90
					}
				}
			}
		}
	}

	if bestSingleIdx >= 0 && (bestPairScore < 0 || bestSingleScore >= bestPairScore) {
		c := candidates[bestSingleIdx]
		first, last := splitBoliviaTokensIntoFirstAndLast(c.words, false)
		return first, last, strings.TrimSpace(first + " " + last), "VENTANA_ESTRUCTURAL_BOLIVIA", 91
	}

	if bestPairA >= 0 && bestPairB >= 0 {
		c0, c1 := candidates[bestPairA], candidates[bestPairB]
		// Asegurar que al menos uno tenga puntaje antroponímico si ambos son de 1 sola palabra sin puntaje
		if c0.firstScore+c0.lastScore+c1.firstScore+c1.lastScore > 0 || len(c0.words)+len(c1.words) >= 3 {
			c0IsSurname := c0.lastScore > c0.firstScore && c1.firstScore >= c1.lastScore
			if c0IsSurname {
				first := toTitleCase(c1.text)
				last := toTitleCase(c0.text)
				return first, last, strings.TrimSpace(first + " " + last), "VENTANA_ESTRUCTURAL_BOLIVIA", 90
			}
			first := toTitleCase(c0.text)
			last := toTitleCase(c1.text)
			return first, last, strings.TrimSpace(first + " " + last), "VENTANA_ESTRUCTURAL_BOLIVIA", 90
		}
	}

	if len(candidates) >= 1 && len(candidates[0].words) >= 2 && (candidates[0].firstScore > 0 || candidates[0].lastScore > 0) {
		first, last := splitBoliviaTokensIntoFirstAndLast(candidates[0].words, false)
		return first, last, strings.TrimSpace(first + " " + last), "VENTANA_ESTRUCTURAL_BOLIVIA", 86
	}

	// Si solo habíamos encontrado givenNames o combinedSurnames parcialmente en Estrategia 1
	if givenNames != "" || combinedSurnames != "" {
		first := toTitleCase(givenNames)
		last := toTitleCase(combinedSurnames)
		return first, last, strings.TrimSpace(first + " " + last), "ETIQUETAS_SEGIP_PARCIAL", 75
	}

	return "", "", "", "", 0
}

func isAnyBoliviaLabelLine(line string) bool {
	return reBolNombresLabel.MatchString(line) ||
		reBolApellidosLabel.MatchString(line) ||
		reBolPrimerApLabel.MatchString(line) ||
		reBolSegundoApLabel.MatchString(line) ||
		reBothApellidoHeaders.MatchString(line)
}

func isPureBoliviaLabelLine(line string) bool {
	if !isAnyBoliviaLabelLine(line) {
		return false
	}
	// Si es etiqueta pero además contiene valor de nombre en la misma línea, no es etiqueta pura
	if m := reBolNombresLabel.FindStringSubmatch(line); m != nil && sanitizeBoliviaNameTokens(m[1], 3, false) != "" {
		return false
	}
	if m := reBolApellidosLabel.FindStringSubmatch(line); m != nil && sanitizeBoliviaNameTokens(m[1], 3, false) != "" {
		return false
	}
	if m := reBolPrimerApLabel.FindStringSubmatch(line); m != nil && sanitizeBoliviaNameTokens(m[1], 2, false) != "" {
		return false
	}
	if m := reBolSegundoApLabel.FindStringSubmatch(line); m != nil && sanitizeBoliviaNameTokens(m[1], 2, false) != "" {
		return false
	}
	return true
}

func sanitizeBoliviaNameTokens(raw string, maxWords int, filterNonNames bool) string {
	base := sanitizePersonTokens(raw, maxWords)
	if base == "" {
		return ""
	}
	if !filterNonNames {
		return base
	}
	words := strings.Fields(base)
	var filtered []string
	for _, w := range words {
		up := strings.ToUpper(w)
		if !nameParticles[up] && isNonNameWord(up) {
			continue
		}
		filtered = append(filtered, up)
	}
	return strings.Join(joinParticles(filtered), " ")
}

// isNonNameWord descarta ocupaciones, lugares y etiquetas, salvo las que también son apellido o nombre (ej. CALLE).
func isNonNameWord(up string) bool {
	folded := foldAccents(up)
	if boliviaSurnamesSet[up] || boliviaSurnamesSet[folded] || boliviaFirstNamesSet[up] || boliviaFirstNamesSet[folded] {
		return false
	}
	return boliviaNonNameWords[up] || boliviaNonNameWords[folded]
}

func scoreBoliviaPersonWords(words []string) (firstScore, lastScore int) {
	for _, w := range words {
		up := strings.ToUpper(nameCore(w))
		folded := foldAccents(up)
		if boliviaFirstNamesSet[up] || boliviaFirstNamesSet[folded] {
			firstScore += 15
		}
		if boliviaSurnamesSet[up] || boliviaSurnamesSet[folded] {
			lastScore += 15
		}
		// Sufijos patronímicos hispanos/andinos típicos de apellidos en Bolivia
		if strings.HasSuffix(folded, "EZ") || strings.HasSuffix(folded, "ANI") || strings.HasSuffix(folded, "ANA") && len(folded) >= 6 || strings.HasSuffix(up, "AÑA") || strings.HasSuffix(folded, "UIA") {
			lastScore += 4
		}
	}
	return firstScore, lastScore
}

func allWordsLookLikeSpanishNames(words []string) bool {
	for _, w := range words {
		up := strings.ToUpper(nameCore(w))
		folded := foldAccents(up)
		if len([]rune(up)) < 3 || boliviaNonNameWords[up] || boliviaNonNameWords[folded] || isForbiddenOrHeaderToken(up) {
			return false
		}
		// Evitar siglas o fragmentos con muchas consonantes seguidas
		consonantRun := 0
		for _, r := range up {
			if !strings.ContainsRune("AEIOUÁÉÍÓÚÜY", r) {
				consonantRun++
				if consonantRun >= 4 {
					return false
				}
			} else {
				consonantRun = 0
			}
		}
	}
	return true
}

// splitBoliviaTokensIntoFirstAndLast separa una lista de palabras (ej. ["MIJAEL", "ROJAS", "MAMANI"] o ["ROJAS", "MAMANI", "MIJAEL"])
// en (FirstName, LastName) usando la base léxica de Bolivia y el orden del documento (preferSurnamesFirst=true en MRZ).
func splitBoliviaTokensIntoFirstAndLast(tokens []string, preferSurnamesFirst bool) (firstName, lastName string) {
	var clean []string
	for _, t := range joinParticles(tokens) {
		up := strings.ToUpper(strings.TrimSpace(t))
		if up != "" && !isForbiddenOrHeaderToken(nameCore(up)) && !isNonNameWord(nameCore(up)) {
			clean = append(clean, up)
		}
	}
	n := len(clean)
	if n == 0 {
		return "", ""
	}
	if n == 1 {
		w := toTitleCase(clean[0])
		if isSurname(clean[0]) && !isFirstName(clean[0]) {
			return "", w
		}
		return w, ""
	}
	if n == 2 {
		w0, w1 := clean[0], clean[1]
		if (isSurname(w0) && isFirstName(w1)) || (preferSurnamesFirst && !isFirstName(w0)) {
			return toTitleCase(w1), toTitleCase(w0)
		}
		return toTitleCase(w0), toTitleCase(w1)
	}
	if n == 3 {
		w0, w1, w2 := clean[0], clean[1], clean[2]
		if preferSurnamesFirst {
			if isFirstName(w0) && isSurname(w2) && !isSurname(w0) {
				return toTitleCase(w0), toTitleCase(w1 + " " + w2)
			}
			return toTitleCase(w2), toTitleCase(w0 + " " + w1)
		}
		if isSurname(w1) && !isFirstName(w1) {
			return toTitleCase(w0), toTitleCase(w1 + " " + w2)
		}
		if isSurname(w0) && isSurname(w1) && isFirstName(w2) {
			return toTitleCase(w2), toTitleCase(w0 + " " + w1)
		}
		if isFirstName(w1) && !isSurname(w1) {
			return toTitleCase(w0 + " " + w1), toTitleCase(w2)
		}
		return toTitleCase(w0), toTitleCase(w1 + " " + w2)
	}

	if preferSurnamesFirst {
		return toTitleCase(strings.Join(clean[2:], " ")), toTitleCase(strings.Join(clean[:2], " "))
	}
	if isSurname(clean[0]) && isSurname(clean[1]) && isFirstName(clean[2]) {
		return toTitleCase(strings.Join(clean[2:], " ")), toTitleCase(strings.Join(clean[:2], " "))
	}
	given := 2
	if n >= 5 && isFirstName(clean[2]) && !isSurname(clean[2]) {
		given = 3
	}
	return toTitleCase(strings.Join(clean[:given], " ")), toTitleCase(strings.Join(clean[given:], " "))
}

// InferGenderFromBoliviaFirstName deduce el sexo ("M" o "F") a partir del nombre de pila si el carnet no lo trae explícito en el frente.
func InferGenderFromBoliviaFirstName(firstName string) string {
	words := strings.Fields(strings.ToUpper(strings.TrimSpace(firstName)))
	if len(words) == 0 {
		return ""
	}
	first := words[0]
	femaleExceptions := map[string]bool{
		"CARMEN": true, "LOURDES": true, "BELEN": true, "BELÉN": true, "CONCEPCION": true,
		"CONCEPCIÓN": true, "CONSUELO": true, "DOLORES": true, "EDITH": true, "ESTHER": true,
		"INES": true, "INÉS": true, "IRIS": true, "ISABEL": true, "JANET": true, "JANETH": true,
		"JUDITH": true, "YUDITH": true, "KAREN": true, "LILIAN": true, "LUZ": true, "MABEL": true,
		"MAGALI": true, "MAGALY": true, "MARIBEL": true, "MARISEL": true, "MARISOL": true, "MARY": true,
		"MERCEDES": true, "MIRIAM": true, "NATIVIDAD": true, "NELLY": true, "NOEMI": true, "NOEMÍ": true,
		"NOHEMI": true, "PILAR": true, "RAQUEL": true, "ROCIO": true, "ROCÍO": true, "ROSARIO": true,
		"ROSMERY": true, "RUTH": true, "SHIRLEY": true, "SOLEDAD": true, "YANETH": true,
		"GLADYS": true, "GLADIS": true, "EVELYN": true, "NICOLE": true, "WENDY": true,
		"BEATRIZ": true, "ELIZABETH": true, "IRENE": true, "CELESTE": true, "GUADALUPE": true,
		"IVONNE": true, "JACQUELINE": true, "JAQUELINE": true, "KATHERINE": true, "MARLENE": true,
		"ARACELI": true, "ANAHI": true, "ANAHÍ": true, "LIZETH": true, "INGRID": true,
		"ASTRID": true, "FLOR": true, "KELLY": true, "DULCE": true, "NAYELI": true, "NAYELY": true,
		"RUBI": true, "RUBÍ": true, "DAISY": true, "MELANIE": true, "STEPHANIE": true, "ABIGAIL": true, "YASMIN": true, "JAZMIN": true, "JASMIN": true,
		"MILAGROS": true, "MARLEN": true, "LISBEL": true, "BETZABEL": true, "BETZABE": true, "MARICRUZ": true, "ANGELES": true,
	}
	if femaleExceptions[first] {
		return "F"
	}
	if strings.HasSuffix(first, "A") && first != "LUCA" && first != "JOSHUA" && first != "BORJA" {
		return "F"
	}
	if boliviaFirstNamesSet[first] {
		return "M"
	}
	// Con un nombre desconocido es mejor dejar el campo vacío que adivinar por la última letra
	return ""
}

// knownNameShare indica qué parte de las palabras son nombres o apellidos conocidos (0 a 1).
func knownNameShare(words []string) float64 {
	known := 0
	for _, w := range words {
		if isFirstName(w) || isSurname(w) {
			known++
		}
	}
	return float64(known) / float64(len(words))
}

// ClearerHolder indica si otra pasada leyó mejor al titular de un carnet clásico, que va en una sola línea.
func ClearerHolder(current, other ParseResult) bool {
	const method = "TITULAR_CLASICO_A"
	if current.DetectedMRZ || other.DetectedMRZ || current.ExtractionMethod != method || other.ExtractionMethod != method {
		return false
	}
	share := func(r ParseResult) float64 { return knownNameShare(joinParticles(strings.Fields(r.Fields.FullName))) }
	return share(other) > share(current)
}
