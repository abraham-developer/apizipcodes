package models

// XMLRecord maps directly to the <table> elements in CPdescarga.xml
type XMLRecord struct {
	Codigo      string `xml:"d_codigo"`
	Asentamiento string `xml:"d_asenta"`
	TipoAsenta  string `xml:"d_tipo_asenta"`
	Municipio   string `xml:"D_mnpio"`
	Estado      string `xml:"d_estado"`
	Ciudad      string `xml:"d_ciudad"`
	CP          string `xml:"d_CP"`
	CEstado     string `xml:"c_estado"`
	COficina    string `xml:"c_oficina"`
	CTipoAsenta string `xml:"c_tipo_asenta"`
	CMnpio      string `xml:"c_mnpio"`
	IDAsenta    string `xml:"id_asenta_cpcons"`
	Zona        string `xml:"d_zona"`
	CCveCiudad  string `xml:"c_cve_ciudad"`
}

// Settlement is the public-facing model returned by the API.
type Settlement struct {
	CodigoPostal   string `json:"codigo_postal"`
	Asentamiento   string `json:"asentamiento"`
	TipoAsentamiento string `json:"tipo_asentamiento"`
	Municipio      string `json:"municipio"`
	Estado         string `json:"estado"`
	Ciudad         string `json:"ciudad"`
	Zona           string `json:"zona"`
	CodigoEstado   string `json:"codigo_estado"`
	CodigoMunicipio string `json:"codigo_municipio"`
	CodigoCiudad   string `json:"codigo_ciudad"`
}

func FromXML(r XMLRecord) Settlement {
	return Settlement{
		CodigoPostal:    r.Codigo,
		Asentamiento:    r.Asentamiento,
		TipoAsentamiento: r.TipoAsenta,
		Municipio:       r.Municipio,
		Estado:          r.Estado,
		Ciudad:          r.Ciudad,
		Zona:            r.Zona,
		CodigoEstado:    r.CEstado,
		CodigoMunicipio: r.CMnpio,
		CodigoCiudad:    r.CCveCiudad,
	}
}
