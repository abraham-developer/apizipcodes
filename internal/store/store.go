package store

import (
	"archive/zip"
	"encoding/xml"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/abrahamcalf/apizipcodes/internal/models"
)

// Stats holds metadata about the loaded dataset.
type Stats struct {
	TotalRecords  int       `json:"total_registros"`
	TotalStates   int       `json:"total_estados"`
	TotalMunicipalities int `json:"total_municipios"`
	TotalCities   int       `json:"total_ciudades"`
	LoadedAt      time.Time `json:"cargado_en"`
	DataPath      string    `json:"ruta_archivo"`
}

type Store struct {
	mu              sync.RWMutex
	byZip           map[string][]models.Settlement // cp -> settlements
	byState         map[string][]models.Settlement // estado_lower -> settlements
	stateNames      map[string]string              // estado_lower -> estado_display
	municipalities  map[string]map[string][]models.Settlement // estado_lower -> municipio_lower -> settlements
	muniNames       map[string]map[string]string   // estado_lower -> municipio_lower -> display name
	cities          map[string]map[string][]models.Settlement // estado_lower -> ciudad_lower -> settlements
	cityNames       map[string]map[string]string
	all             []models.Settlement
	stats           Stats
}

func New() *Store {
	return &Store{}
}

// LoadFromFile accepts a .xml or .zip path and indexes all records.
func (s *Store) LoadFromFile(path string) error {
	var reader io.ReadCloser

	switch strings.ToLower(filepath.Ext(path)) {
	case ".zip":
		zr, err := zip.OpenReader(path)
		if err != nil {
			return fmt.Errorf("abrir zip: %w", err)
		}
		defer zr.Close()

		var xmlFile *zip.File
		for _, f := range zr.File {
			if strings.ToLower(filepath.Ext(f.Name)) == ".xml" {
				xmlFile = f
				break
			}
		}
		if xmlFile == nil {
			return fmt.Errorf("no se encontró archivo .xml dentro del zip")
		}
		rc, err := xmlFile.Open()
		if err != nil {
			return fmt.Errorf("abrir xml dentro del zip: %w", err)
		}
		reader = rc

	case ".xml":
		f, err := os.Open(path)
		if err != nil {
			return fmt.Errorf("abrir xml: %w", err)
		}
		reader = f

	default:
		return fmt.Errorf("formato no soportado: %s (usa .xml o .zip)", filepath.Ext(path))
	}
	defer reader.Close()

	return s.parse(reader, path)
}

func (s *Store) parse(r io.Reader, path string) error {
	byZip := make(map[string][]models.Settlement)
	byState := make(map[string][]models.Settlement)
	stateNames := make(map[string]string)
	municipalities := make(map[string]map[string][]models.Settlement)
	muniNames := make(map[string]map[string]string)
	cities := make(map[string]map[string][]models.Settlement)
	cityNames := make(map[string]map[string]string)
	var all []models.Settlement

	decoder := xml.NewDecoder(r)
	decoder.CharsetReader = func(charset string, input io.Reader) (io.Reader, error) {
		return input, nil
	}

	for {
		tok, err := decoder.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return fmt.Errorf("parsear xml: %w", err)
		}

		se, ok := tok.(xml.StartElement)
		if !ok || se.Name.Local != "table" {
			continue
		}

		var rec models.XMLRecord
		if err := decoder.DecodeElement(&rec, &se); err != nil {
			continue
		}
		if rec.Codigo == "" {
			continue
		}

		s := models.FromXML(rec)
		all = append(all, s)

		// Index by zip
		byZip[s.CodigoPostal] = append(byZip[s.CodigoPostal], s)

		// Index by state
		stateKey := normalize(s.Estado)
		stateNames[stateKey] = s.Estado
		byState[stateKey] = append(byState[stateKey], s)

		// Index by municipality within state
		if municipalities[stateKey] == nil {
			municipalities[stateKey] = make(map[string][]models.Settlement)
			muniNames[stateKey] = make(map[string]string)
		}
		muniKey := normalize(s.Municipio)
		muniNames[stateKey][muniKey] = s.Municipio
		municipalities[stateKey][muniKey] = append(municipalities[stateKey][muniKey], s)

		// Index by city within state
		if s.Ciudad != "" {
			if cities[stateKey] == nil {
				cities[stateKey] = make(map[string][]models.Settlement)
				cityNames[stateKey] = make(map[string]string)
			}
			cityKey := normalize(s.Ciudad)
			cityNames[stateKey][cityKey] = s.Ciudad
			cities[stateKey][cityKey] = append(cities[stateKey][cityKey], s)
		}
	}

	// Count unique municipalities and cities
	totalMunis := 0
	for _, m := range municipalities {
		totalMunis += len(m)
	}
	totalCities := 0
	for _, c := range cities {
		totalCities += len(c)
	}

	st := Stats{
		TotalRecords:        len(all),
		TotalStates:         len(stateNames),
		TotalMunicipalities: totalMunis,
		TotalCities:         totalCities,
		LoadedAt:            time.Now(),
		DataPath:            path,
	}

	// Atomic swap
	s.mu.Lock()
	s.byZip = byZip
	s.byState = byState
	s.stateNames = stateNames
	s.municipalities = municipalities
	s.muniNames = muniNames
	s.cities = cities
	s.cityNames = cityNames
	s.all = all
	s.stats = st
	s.mu.Unlock()

	return nil
}

// --- Query methods ---

func (s *Store) GetByZip(cp string) ([]models.Settlement, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	res, ok := s.byZip[cp]
	return res, ok
}

func (s *Store) ListStates() []string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	names := make([]string, 0, len(s.stateNames))
	for _, v := range s.stateNames {
		names = append(names, v)
	}
	sort.Strings(names)
	return names
}

func (s *Store) ListMunicipalities(estado string) ([]string, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	key := normalize(estado)
	munis, ok := s.muniNames[key]
	if !ok {
		return nil, false
	}
	names := make([]string, 0, len(munis))
	for _, v := range munis {
		names = append(names, v)
	}
	sort.Strings(names)
	return names, true
}

func (s *Store) ListCities(estado string) ([]string, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	key := normalize(estado)
	cs, ok := s.cityNames[key]
	if !ok {
		return nil, false
	}
	names := make([]string, 0, len(cs))
	for _, v := range cs {
		names = append(names, v)
	}
	sort.Strings(names)
	return names, true
}

func (s *Store) GetByState(estado string) ([]models.Settlement, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	key := normalize(estado)
	res, ok := s.byState[key]
	return res, ok
}

func (s *Store) GetByMunicipality(estado, municipio string) ([]models.Settlement, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	stateKey := normalize(estado)
	muniKey := normalize(municipio)
	munis, ok := s.municipalities[stateKey]
	if !ok {
		return nil, false
	}
	res, ok := munis[muniKey]
	return res, ok
}

func (s *Store) GetByCity(estado, ciudad string) ([]models.Settlement, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	stateKey := normalize(estado)
	cityKey := normalize(ciudad)
	cs, ok := s.cities[stateKey]
	if !ok {
		return nil, false
	}
	res, ok := cs[cityKey]
	return res, ok
}

type SearchFilter struct {
	Query     string
	Estado    string
	Municipio string
	Tipo      string
	Zona      string
}

func (s *Store) Search(f SearchFilter, limit, offset int) ([]models.Settlement, int) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	q := normalize(f.Query)
	estado := normalize(f.Estado)
	municipio := normalize(f.Municipio)
	tipo := normalize(f.Tipo)
	zona := normalize(f.Zona)

	var matched []models.Settlement
	for _, row := range s.all {
		if q != "" && !strings.Contains(normalize(row.Asentamiento), q) &&
			!strings.Contains(normalize(row.Ciudad), q) &&
			!strings.Contains(normalize(row.Municipio), q) &&
			!strings.Contains(row.CodigoPostal, q) {
			continue
		}
		if estado != "" && !strings.Contains(normalize(row.Estado), estado) {
			continue
		}
		if municipio != "" && !strings.Contains(normalize(row.Municipio), municipio) {
			continue
		}
		if tipo != "" && normalize(row.TipoAsentamiento) != tipo {
			continue
		}
		if zona != "" && normalize(row.Zona) != zona {
			continue
		}
		matched = append(matched, row)
	}

	total := len(matched)
	if offset >= total {
		return []models.Settlement{}, total
	}
	end := offset + limit
	if end > total {
		end = total
	}
	return matched[offset:end], total
}

func (s *Store) GetStats() Stats {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.stats
}

// normalize lowercases and removes extra spaces for comparison.
func normalize(s string) string {
	return strings.ToLower(strings.TrimSpace(s))
}
