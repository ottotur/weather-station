package fmi

import (
	"errors"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"time"

	"weather-station/internal/weather"
)

const (
	gmlcov         = "http://www.opengis.net/gmlcov/1.0"
	sams           = "http://www.opengis.net/samplingSpatial/2.0"
	target         = "http://xml.fmi.fi/namespace/om/atmosphericfeatures/1.1"
	weatherCRS     = "http://xml.fmi.fi/gml/crs/compoundCRS.php?crs=4326&time=unixtime"
	pointCRS       = "http://www.opengis.net/def/crs/EPSG/0/4326"
	weatherProcess = "http://xml.fmi.fi/inspire/process/harmonie_scandinavia_surface"
)

// child requires exactly one direct child, not just a matching descendant.
func child(e *element, space, name string) (*element, error) {
	var found *element
	for _, n := range e.Children {
		if n.Name.Space == space && n.Name.Local == name {
			if found != nil {
				return nil, fmt.Errorf("duplicate %s", name)
			}
			found = n
		}
	}
	if found == nil {
		return nil, fmt.Errorf("missing %s", name)
	}
	return found, nil
}

func path(e *element, names ...xmlPath) (*element, error) {
	var err error
	for _, name := range names {
		e, err = child(e, name.space, name.local)
		if err != nil {
			return nil, err
		}
	}
	return e, nil
}

type xmlPath struct{ space, local string }

// inlineChild accepts exactly one inline representation and no competing reference.
func inlineChild(e *element, space, local string) (*element, error) {
	if _, present := e.attribute(xlink, "href"); present || strings.TrimSpace(e.Text) != "" || len(e.Children) != 1 {
		return nil, fmt.Errorf("ambiguous %s structure", e.Name.Local)
	}
	return child(e, space, local)
}

func inlinePath(e *element, names ...xmlPath) (*element, error) {
	var err error
	for _, name := range names {
		e, err = inlineChild(e, name.space, name.local)
		if err != nil {
			return nil, err
		}
	}
	return e, nil
}

func metadataField(field *element) (string, error) {
	name := field.attr("", "name")
	for _, attr := range field.Attrs {
		if !((attr.Name.Space == "" && attr.Name.Local == "name") || (attr.Name.Space == xlink && attr.Name.Local == "href")) {
			return "", errors.New("unsupported field attribute")
		}
	}
	switch name {
	case "Temperature", "WindSpeedMS", "WindGust", "WindDirection", "WeatherSymbol3", "Precipitation1h":
	default:
		return "", errors.New("unknown field")
	}
	// Only the observed FMI field reference representation is recognized.
	if len(field.Children) != 0 || strings.TrimSpace(field.Text) != "" {
		return "", errors.New("unsupported inline field metadata")
	}
	u, err := url.Parse(field.attr(xlink, "href"))
	if err != nil || u.Scheme != "https" || u.Host != "opendata.fmi.fi" || u.Path != "/meta" || u.Fragment != "" || u.User != nil {
		return "", errors.New("unknown field metadata reference")
	}
	q, err := url.ParseQuery(u.RawQuery)
	if err != nil || len(q) != 3 || len(q["observableProperty"]) != 1 || q.Get("observableProperty") != "forecast" ||
		len(q["param"]) != 1 || q.Get("param") != name || len(q["language"]) != 1 || q.Get("language") != "eng" {
		return "", errors.New("contradictory field metadata reference")
	}
	return name, nil
}

func coordinates(s string) (float64, float64, error) {
	parts := strings.Fields(s)
	if len(parts) != 2 {
		return 0, 0, errors.New("invalid point")
	}
	lat, e1 := strconv.ParseFloat(parts[0], 64)
	lon, e2 := strconv.ParseFloat(parts[1], 64)
	if e1 != nil || e2 != nil || !(weather.Location{Latitude: lat, Longitude: lon}).Valid() {
		return 0, 0, errors.New("invalid coordinates")
	}
	return lat, lon, nil
}

func weatherValue(name, text string) *float64 {
	v, err := strconv.ParseFloat(text, 64)
	if err != nil || !weather.ValidValue(weather.Field(name), v) {
		return nil
	}
	return &v
}

// ParseCottageWeather parses the limited FMI MultiPointCoverage representation.
func ParseCottageWeather(data []byte, now time.Time) (*weather.Forecast, error) {
	return parseCottageWeather(data, now, weather.DefaultCottageLocation())
}

func parseCottageWeather(data []byte, now time.Time, requested weather.Location) (*weather.Forecast, error) {
	if !requested.Valid() {
		return nil, errors.New("invalid requested point")
	}
	root, err := document(data)
	if err != nil {
		return nil, err
	}
	members := root.all(wfs, "member")
	if len(members) != 1 {
		return nil, errors.New("expected one forecast member")
	}
	series, err := child(members[0], omso, "GridSeriesObservation")
	if err != nil || len(members[0].Children) != 1 {
		return nil, errors.New("invalid forecast member")
	}
	// Reject ambiguous ids globally, including ids on objects of unexpected types.
	ids := make(map[string]bool)
	var checkIDs func(*element) error
	checkIDs = func(e *element) error {
		if id, ok := e.attribute(gml, "id"); ok {
			if id == "" || ids[id] {
				return errors.New("duplicate or empty gml id")
			}
			ids[id] = true
		}
		for _, c := range e.Children {
			if err := checkIDs(c); err != nil {
				return err
			}
		}
		return nil
	}
	if err := checkIDs(root); err != nil {
		return nil, err
	}
	for _, kind := range []string{"TimeInstant", "TimePeriod"} {
		for _, object := range root.all(gml, kind) {
			if frame, present := object.attribute("", "frame"); present && frame != "#ISO-8601" {
				return nil, errors.New("unsupported time reference system")
			}
			if _, present := object.attribute(xlink, "href"); present {
				return nil, errors.New("unsupported reference on time object")
			}
		}
	}
	phenomenon, err := child(series, om, "phenomenonTime")
	if err != nil {
		return nil, err
	}
	if href, ok := phenomenon.attribute(xlink, "href"); ok {
		if !strings.HasPrefix(href, "#") || len(href) < 2 || len(phenomenon.Children) != 0 || strings.TrimSpace(phenomenon.Text) != "" {
			return nil, errors.New("invalid period reference")
		}
		var match *element
		for _, p := range root.all(gml, "TimePeriod") {
			if p.attr(gml, "id") == href[1:] {
				match = p
			}
		}
		if match == nil {
			return nil, errors.New("unresolved period reference")
		}
		phenomenon = match
	} else {
		phenomenon, err = child(phenomenon, gml, "TimePeriod")
		if err != nil {
			return nil, err
		}
	}
	begin, err := periodBoundary(root, phenomenon, "beginPosition", "begin")
	if err != nil {
		return nil, err
	}
	end, err := periodBoundary(root, phenomenon, "endPosition", "end")
	if err != nil || end.Before(begin) {
		return nil, errors.New("invalid period")
	}
	resultNode, err := child(series, om, "resultTime")
	if err != nil {
		return nil, err
	}
	result, err := instant(root, resultNode)
	if err != nil {
		return nil, err
	}
	procedure, err := child(series, om, "procedure")
	if err != nil || procedure.attr(xlink, "href") != weatherProcess {
		return nil, errors.New("unexpected forecast procedure")
	}
	params := series.all(om, "NamedValue")
	if len(params) != 1 {
		return nil, errors.New("ambiguous analysis parameter")
	}
	name, err := child(params[0], om, "name")
	if err != nil || name.attr(xlink, "href") != weatherProcess {
		return nil, errors.New("unknown analysis parameter")
	}
	value, err := child(params[0], om, "value")
	if err != nil {
		return nil, err
	}
	analysis, err := instant(root, value)
	if err != nil || analysis.After(now) {
		return nil, errors.New("invalid analysis time")
	}
	shape, err := path(series, xmlPath{om, "featureOfInterest"}, xmlPath{sams, "SF_SpatialSamplingFeature"}, xmlPath{sams, "shape"}, xmlPath{gml, "MultiPoint"}, xmlPath{gml, "pointMembers"}, xmlPath{gml, "Point"})
	if err != nil || shape.attr("", "srsName") != pointCRS || shape.attr("", "srsDimension") != "2" {
		return nil, errors.New("invalid representative point")
	}
	representative, err := one(series, target, "representativePoint")
	if err != nil || shape.attr(gml, "id") == "" || representative.attr(xlink, "href") != "#"+shape.attr(gml, "id") {
		return nil, errors.New("invalid representative point reference")
	}
	pos, err := child(shape, gml, "pos")
	if err != nil {
		return nil, err
	}
	lat, lon, err := coordinates(pos.Text)
	if err != nil || !(weather.Location{Latitude: lat, Longitude: lon}).WithinMetre(requested) {
		return nil, errors.New("wrong representative point")
	}
	resultProperty, err := child(series, om, "result")
	if err != nil {
		return nil, err
	}
	coverage, err := inlineChild(resultProperty, gmlcov, "MultiPointCoverage")
	if err != nil {
		return nil, err
	}
	if _, present := coverage.attribute(xlink, "href"); present {
		return nil, errors.New("unsupported coverage reference")
	}
	domainProperty, err := child(coverage, gml, "domainSet")
	if err != nil {
		return nil, err
	}
	domain, err := inlineChild(domainProperty, gmlcov, "SimpleMultiPoint")
	if err != nil || domain.attr("", "srsName") != weatherCRS || domain.attr("", "srsDimension") != "3" {
		return nil, errors.New("invalid domain CRS")
	}
	positions, err := inlineChild(domain, gmlcov, "positions")
	if err != nil || len(positions.Children) != 0 {
		return nil, errors.New("invalid positions")
	}
	if _, present := positions.attribute(xlink, "href"); present {
		return nil, errors.New("invalid positions reference")
	}
	mapping, err := child(coverage, gml, "coverageFunction")
	if err != nil {
		return nil, err
	}
	rule, err := inlinePath(mapping, xmlPath{gml, "CoverageMappingRule"}, xmlPath{gml, "ruleDefinition"})
	if err != nil || strings.TrimSpace(rule.Text) != "Linear" {
		return nil, errors.New("unsupported coverage function")
	}
	if _, present := rule.attribute(xlink, "href"); present || len(rule.Children) != 0 {
		return nil, errors.New("invalid coverage rule")
	}
	rangeType, err := child(coverage, gmlcov, "rangeType")
	if err != nil {
		return nil, err
	}
	record, err := inlineChild(rangeType, swe, "DataRecord")
	if err != nil {
		return nil, err
	}
	if _, present := record.attribute(xlink, "href"); present {
		return nil, errors.New("invalid record reference")
	}
	var fields []string
	seen := map[string]bool{}
	for _, field := range record.Children {
		if field.Name.Space != swe || field.Name.Local != "field" {
			return nil, errors.New("unknown record structure")
		}
		name, err := metadataField(field)
		if err != nil || seen[name] {
			return nil, errors.New("invalid or duplicate field")
		}
		seen[name] = true
		fields = append(fields, name)
	}
	for _, name := range []string{"Temperature", "WindSpeedMS", "WindGust", "WindDirection"} {
		if !seen[name] {
			return nil, errors.New("missing field")
		}
	}
	rangeSet, err := child(coverage, gml, "rangeSet")
	if err != nil {
		return nil, err
	}
	block, err := inlineChild(rangeSet, gml, "DataBlock")
	if err != nil {
		return nil, err
	}
	if _, present := block.attribute(xlink, "href"); present || strings.TrimSpace(block.Text) != "" || len(block.Children) != 2 {
		return nil, errors.New("ambiguous data block")
	}
	parameters, err := child(block, gml, "rangeParameters")
	if err != nil {
		return nil, err
	}
	if _, present := parameters.attribute(xlink, "href"); present || len(parameters.Children) != 0 || strings.TrimSpace(parameters.Text) != "" {
		return nil, errors.New("unsupported range parameters")
	}
	values, err := child(block, gml, "doubleOrNilReasonTupleList")
	if err != nil || len(values.Children) != 0 {
		return nil, errors.New("invalid values")
	}
	if _, present := values.attribute(xlink, "href"); present {
		return nil, errors.New("invalid value reference")
	}
	p := strings.Fields(positions.Text)
	v := strings.Fields(values.Text)
	if len(p) == 0 || len(p)%3 != 0 || len(v) != len(p)/3*len(fields) {
		return nil, errors.New("inconsistent coverage dimensions")
	}
	f := &weather.Forecast{
		Requested:    requested,
		Returned:     weather.Location{Latitude: lat, Longitude: lon},
		AnalysisTime: analysis, ResultTime: result, FetchedAt: now,
		Units: weather.ForecastUnits(),
	}
	future := false
	for i := 0; i < len(p)/3; i++ {
		pointLat, pointLon, err := coordinates(p[i*3] + " " + p[i*3+1])
		if err != nil || !(weather.Location{Latitude: pointLat, Longitude: pointLon}).WithinMetre(f.Requested) || pointLat != lat || pointLon != lon {
			return nil, errors.New("inconsistent domain point")
		}
		seconds, err := strconv.ParseInt(p[i*3+2], 10, 64)
		if err != nil {
			return nil, errors.New("invalid unix time")
		}
		t := time.Unix(seconds, 0).UTC()
		if t.Before(begin) || t.After(end) || (len(f.Points) > 0 && !t.After(f.Points[len(f.Points)-1].Time)) {
			return nil, errors.New("invalid forecast time")
		}
		point := weather.Point{Time: t}
		for j, field := range fields {
			value := weatherValue(field, v[i*len(fields)+j])
			switch field {
			case "Temperature":
				point.Temperature = value
			case "WindSpeedMS":
				point.WindSpeed = value
			case "WindGust":
				point.WindGust = value
			case "WindDirection":
				point.WindDirection = value
			}
		}
		if !t.Before(now) && !t.After(now.Add(48*time.Hour)) && (point.Temperature != nil || point.WindSpeed != nil || point.WindGust != nil || point.WindDirection != nil) {
			future = true
		}
		f.Points = append(f.Points, point)
	}
	if !future {
		return nil, errors.New("no future values")
	}
	return f, nil
}
