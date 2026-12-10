package fmi

import (
	"encoding/xml"
	"errors"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"time"

	"weather-station/internal/offshore"
	"weather-station/internal/weather"
)

const (
	gmlcov         = "http://www.opengis.net/gmlcov/1.0"
	sam            = "http://www.opengis.net/sampling/2.0"
	sams           = "http://www.opengis.net/samplingSpatial/2.0"
	target         = "http://xml.fmi.fi/namespace/om/atmosphericfeatures/1.1"
	weatherCRS     = "http://xml.fmi.fi/gml/crs/compoundCRS.php?crs=4326&time=unixtime"
	pointCRS       = "http://www.opengis.net/def/crs/EPSG/0/4326"
	weatherProcess = "http://xml.fmi.fi/inspire/process/harmonie_scandinavia_surface"
	editedProcess  = "http://xml.fmi.fi/inspire/process/pal_skandinavia"
)

var errFeelsLikeMetadata = errors.New("invalid FeelsLike metadata")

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

type xmlPath struct{ space, local string }

func weatherChildren(e *element, allowed ...xmlPath) error {
	if _, present := e.attribute(xlink, "href"); present || strings.TrimSpace(e.Text) != "" {
		return fmt.Errorf("ambiguous %s structure", e.Name.Local)
	}
	for _, c := range e.Children {
		known := c.Name.Space == gml && (c.Name.Local == "name" || c.Name.Local == "description" || c.Name.Local == "identifier")
		if known && len(c.Children) != 0 {
			return fmt.Errorf("invalid %s metadata", c.Name.Local)
		}
		for _, a := range allowed {
			if c.Name.Space == a.space && c.Name.Local == a.local {
				known = true
			}
		}
		if !known {
			return fmt.Errorf("unexpected %s child of %s", c.Name.Local, e.Name.Local)
		}
	}
	return nil
}

// weatherInstant accepts one inline instant or one unambiguous local reference.
func weatherInstant(root, property *element) (time.Time, error) {
	object := property
	if property.Name.Space != gml || property.Name.Local != "TimeInstant" {
		if href, present := property.attribute(xlink, "href"); present {
			if len(property.Children) != 0 || strings.TrimSpace(property.Text) != "" || !strings.HasPrefix(href, "#") || len(href) < 2 {
				return time.Time{}, errors.New("invalid time reference")
			}
			var found []*element
			for _, candidate := range root.all(gml, "TimeInstant") {
				if candidate.attr(gml, "id") == href[1:] {
					found = append(found, candidate)
				}
			}
			if len(found) != 1 {
				return time.Time{}, errors.New("unresolved time reference")
			}
			object = found[0]
		} else {
			var err error
			object, err = inlineChild(property, gml, "TimeInstant")
			if err != nil {
				return time.Time{}, err
			}
		}
	}
	if err := weatherChildren(object, xmlPath{gml, "timePosition"}); err != nil {
		return time.Time{}, err
	}
	position, err := child(object, gml, "timePosition")
	if err != nil || len(position.Children) != 0 {
		return time.Time{}, errors.New("invalid time position")
	}
	return utcPosition(position)
}

func weatherPeriodBoundary(root, period *element, positionName, propertyName string) (time.Time, error) {
	var boundary *element
	for _, c := range period.Children {
		if c.Name.Space == gml && (c.Name.Local == positionName || c.Name.Local == propertyName) {
			if boundary != nil {
				return time.Time{}, errors.New("ambiguous period boundary")
			}
			boundary = c
		}
	}
	if boundary == nil {
		return time.Time{}, errors.New("missing period boundary")
	}
	if boundary.Name.Local == propertyName {
		return weatherInstant(root, boundary)
	}
	if len(boundary.Children) != 0 {
		return time.Time{}, errors.New("invalid period position")
	}
	return utcPosition(boundary)
}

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
	case "Temperature", "FeelsLike", "WindSpeedMS", "WindGust", "HourlyMaximumGust", "WindDirection", "WeatherSymbol3", "Precipitation1h", "SigWaveHeight", "WaveDirection":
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

// coordinateReference accepts inherited attributes or declarations matching the parent.
func coordinateReference(node *element, crs, dimension string) error {
	if value, present := node.attribute("", "srsName"); present && value != crs {
		return errors.New("invalid coordinate CRS")
	}
	if value, present := node.attribute("", "srsDimension"); present && value != dimension {
		return errors.New("invalid coordinate dimension")
	}
	return nil
}

func weatherValue(name, text string) *float64 {
	v, err := strconv.ParseFloat(text, 64)
	if name == "SigWaveHeight" || name == "WaveDirection" {
		if err != nil || (name == "SigWaveHeight" && !offshore.ValidHeight(v)) || (name == "WaveDirection" && !offshore.ValidDirection(v)) {
			return nil
		}
		return &v
	}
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
	return parseWeatherSource(data, now, requested, "")
}

func parseWeatherSource(data []byte, now time.Time, requested weather.Location, source string) (*weather.Forecast, error) {
	coverage, err := parseForecastCoverage(data, now, requested, source)
	if err != nil {
		return nil, err
	}
	f := &weather.Forecast{
		Requested: coverage.requested, Returned: coverage.returned,
		AnalysisTime: coverage.analysisTime, ResultTime: coverage.resultTime, FetchedAt: coverage.fetchedAt,
		Units: weather.ForecastUnits(),
	}
	for _, row := range coverage.points {
		p := weather.Point{
			Time: row.time, Temperature: row.values["Temperature"], FeelsLike: row.values["FeelsLike"],
			WindSpeed: row.values["WindSpeedMS"], WindDirection: row.values["WindDirection"],
			Precipitation: row.values["Precipitation1h"],
		}
		p.WindGust = row.windGust
		if value := row.values["WeatherSymbol3"]; value != nil {
			symbol := int(*value)
			p.WeatherSymbol = &symbol
		}
		f.Points = append(f.Points, p)
	}
	return f, nil
}

// forecastCoverage is an FMI-specific intermediate, not a published domain model.
type forecastCoverage struct {
	requested, returned                 weather.Location
	analysisTime, resultTime, fetchedAt time.Time
	points                              []coveragePoint
}

type coveragePoint struct {
	time     time.Time
	values   map[string]*float64
	windGust *float64
}

func parseForecastCoverage(data []byte, now time.Time, requested weather.Location, source string) (*forecastCoverage, error) {
	process, pointReference, domainReference := weatherProcess, pointCRS, weatherCRS
	if source == "edited" || source == "wam" {
		if source == "edited" {
			process = editedProcess
		} else {
			process = "http://xml.fmi.fi/inspire/process/wam"
		}
		pointReference = "http://www.opengis.net/def/crs/EPSG/0/4258"
		domainReference = "http://xml.fmi.fi/gml/crs/compoundCRS.php?crs=4258&time=unixtime"
	}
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
	// Reject duplicate attributes and ambiguous ids throughout the weather response.
	ids := make(map[string]bool)
	var checkStructure func(*element) error
	checkStructure = func(e *element) error {
		attributes := make(map[xml.Name]bool, len(e.Attrs))
		for _, attr := range e.Attrs {
			if attributes[attr.Name] {
				return fmt.Errorf("duplicate attribute %s on %s", attr.Name.Local, e.Name.Local)
			}
			attributes[attr.Name] = true
		}
		if id, ok := e.attribute(gml, "id"); ok {
			if id == "" || ids[id] {
				return errors.New("duplicate or empty gml id")
			}
			ids[id] = true
		}
		for _, c := range e.Children {
			if err := checkStructure(c); err != nil {
				return err
			}
		}
		return nil
	}
	if err := checkStructure(root); err != nil {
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
		phenomenon, err = inlineChild(phenomenon, gml, "TimePeriod")
		if err != nil {
			return nil, err
		}
	}
	if err := weatherChildren(phenomenon, xmlPath{gml, "beginPosition"}, xmlPath{gml, "begin"}, xmlPath{gml, "endPosition"}, xmlPath{gml, "end"}); err != nil {
		return nil, err
	}
	begin, err := weatherPeriodBoundary(root, phenomenon, "beginPosition", "begin")
	if err != nil {
		return nil, err
	}
	end, err := weatherPeriodBoundary(root, phenomenon, "endPosition", "end")
	if err != nil || end.Before(begin) {
		return nil, errors.New("invalid period")
	}
	resultNode, err := child(series, om, "resultTime")
	if err != nil {
		return nil, err
	}
	result, err := weatherInstant(root, resultNode)
	if err != nil {
		return nil, err
	}
	procedure, err := child(series, om, "procedure")
	if err != nil || procedure.attr(xlink, "href") != process {
		return nil, errors.New("unexpected forecast procedure")
	}
	params := series.all(om, "NamedValue")
	if len(params) != 1 {
		return nil, errors.New("ambiguous analysis parameter")
	}
	name, err := child(params[0], om, "name")
	if err != nil || name.attr(xlink, "href") != process {
		return nil, errors.New("unknown analysis parameter")
	}
	value, err := child(params[0], om, "value")
	if err != nil {
		return nil, err
	}
	analysis, err := weatherInstant(root, value)
	if err != nil || analysis.After(now) {
		return nil, errors.New("invalid analysis time")
	}
	feature, err := child(series, om, "featureOfInterest")
	if err != nil {
		return nil, err
	}
	sampling, err := inlineChild(feature, sams, "SF_SpatialSamplingFeature")
	if err != nil {
		return nil, err
	}
	if err := weatherChildren(sampling, xmlPath{sam, "sampledFeature"}, xmlPath{sams, "shape"}); err != nil {
		return nil, err
	}
	shapeProperty, err := child(sampling, sams, "shape")
	if err != nil {
		return nil, err
	}
	multiPoint, err := inlineChild(shapeProperty, gml, "MultiPoint")
	if err != nil {
		return nil, err
	}
	if err := weatherChildren(multiPoint, xmlPath{gml, "pointMembers"}); err != nil {
		return nil, err
	}
	membersProperty, err := child(multiPoint, gml, "pointMembers")
	if err != nil {
		return nil, err
	}
	shape, err := inlineChild(membersProperty, gml, "Point")
	if err != nil || shape.attr("", "srsName") != pointReference || shape.attr("", "srsDimension") != "2" {
		return nil, errors.New("invalid representative point")
	}
	if err := weatherChildren(shape, xmlPath{gml, "pos"}); err != nil {
		return nil, err
	}
	representative, err := one(series, target, "representativePoint")
	if err != nil || shape.attr(gml, "id") == "" || representative.attr(xlink, "href") != "#"+shape.attr(gml, "id") || len(representative.Children) != 0 || strings.TrimSpace(representative.Text) != "" {
		return nil, errors.New("invalid representative point reference")
	}
	pos, err := child(shape, gml, "pos")
	if err != nil || len(pos.Children) != 0 {
		return nil, errors.New("invalid position")
	}
	if _, present := pos.attribute(xlink, "href"); present {
		return nil, errors.New("invalid position reference")
	}
	if err := coordinateReference(pos, pointReference, "2"); err != nil {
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
	if err != nil || domain.attr("", "srsName") != domainReference || domain.attr("", "srsDimension") != "3" {
		return nil, errors.New("invalid domain CRS")
	}
	positions, err := inlineChild(domain, gmlcov, "positions")
	if err != nil || len(positions.Children) != 0 {
		return nil, errors.New("invalid positions")
	}
	if _, present := positions.attribute(xlink, "href"); present {
		return nil, errors.New("invalid positions reference")
	}
	if err := coordinateReference(positions, domainReference, "3"); err != nil {
		return nil, err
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
		if err != nil && field.attr("", "name") == "FeelsLike" {
			return nil, fmt.Errorf("%w: expected %q, got %q: %v", errFeelsLikeMetadata, "https://opendata.fmi.fi/meta?observableProperty=forecast&param=FeelsLike&language=eng", field.attr(xlink, "href"), err)
		}
		if err != nil || seen[name] {
			return nil, errors.New("invalid or duplicate field")
		}
		if source == "edited" && name != "Temperature" && name != "FeelsLike" && name != "WeatherSymbol3" && name != "WindSpeedMS" && name != "WindDirection" && name != "HourlyMaximumGust" && name != "Precipitation1h" {
			return nil, errors.New("unexpected edited field")
		}
		if source == "harmonie" && name != "WindSpeedMS" && name != "WindDirection" && name != "WindGust" {
			return nil, errors.New("unexpected harmonie field")
		}
		if source == "wam" && name != "SigWaveHeight" && name != "WaveDirection" {
			return nil, errors.New("unexpected wam field")
		}
		if source != "wam" && (name == "SigWaveHeight" || name == "WaveDirection") {
			return nil, errors.New("unexpected wave field")
		}
		seen[name] = true
		fields = append(fields, name)
	}
	required := []string{"Temperature", "WindSpeedMS", "WindGust", "WindDirection"}
	if source == "edited" {
		required = []string{"Temperature", "WindSpeedMS", "WindDirection", "HourlyMaximumGust"}
	} else if source == "harmonie" {
		required = []string{"WindSpeedMS", "WindDirection", "WindGust"}
	} else if source == "wam" {
		required = []string{"SigWaveHeight", "WaveDirection"}
	}
	for _, name := range required {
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
	f := &forecastCoverage{
		requested: requested, returned: weather.Location{Latitude: lat, Longitude: lon},
		analysisTime: analysis, resultTime: result, fetchedAt: now,
	}
	future := false
	var previous time.Time
	for i := 0; i < len(p)/3; i++ {
		pointLat, pointLon, err := coordinates(p[i*3] + " " + p[i*3+1])
		if err != nil || !(weather.Location{Latitude: pointLat, Longitude: pointLon}).WithinMetre(f.requested) || (source != "wam" && (pointLat != lat || pointLon != lon)) {
			return nil, errors.New("inconsistent domain point")
		}
		seconds, err := strconv.ParseInt(p[i*3+2], 10, 64)
		if err != nil {
			return nil, errors.New("invalid unix time")
		}
		t := time.Unix(seconds, 0).UTC()
		if t.Before(begin) || t.After(end) || (!previous.IsZero() && !t.After(previous)) || (source == "wam" && !t.Equal(t.Truncate(time.Hour))) {
			return nil, errors.New("invalid forecast time")
		}
		previous = t
		point := coveragePoint{time: t, values: make(map[string]*float64, len(fields))}
		allNaN := true
		for j, field := range fields {
			raw := v[i*len(fields)+j]
			if raw != "NaN" {
				allNaN = false
			}
			point.values[field] = weatherValue(field, raw)
			if field == "WindGust" || field == "HourlyMaximumGust" {
				point.windGust = point.values[field]
			}
		}
		if source == "edited" && allNaN {
			continue
		}
		if !t.Before(now) && !t.After(now.Add(48*time.Hour)) && (point.values["Temperature"] != nil || point.values["WindSpeedMS"] != nil || point.windGust != nil || point.values["WindDirection"] != nil) {
			future = true
		}
		if source == "wam" && !t.Before(now.UTC().Truncate(time.Hour)) && !t.After(now.Add(48*time.Hour)) && point.values["SigWaveHeight"] != nil {
			future = true
		}
		f.points = append(f.points, point)
	}
	if !future {
		return nil, errors.New("no future values")
	}
	return f, nil
}
