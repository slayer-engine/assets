// Original fictional alpine terrain for native Slayer.
package main

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
)

type v [3]float64
type mesh map[string][]v

var smoothTerrain = map[v]v{}

func point(e, n, u float64) v            { return v{e, u, -n} }
func (m mesh) tri(mat string, a, b, c v) { m[mat] = append(m[mat], a, b, c) }

type peak struct{ e, n, h, spreadE, spreadN float64 }
type ridge struct {
	west, east, near, far float64

	grain   float64
	palette string
	peaks   []peak
}

func (r ridge) height(e, n float64) float64 {
	bends := .043 * (r.east - r.west) * math.Sin(n*.007)
	summit := 0.0
	for _, p := range r.peaks {
		x, y := (e-p.e+bends)/p.spreadE, (n-p.n)/p.spreadN
		d := math.Sqrt(x*x + y*y)
		top := p.h * math.Pow(math.Max(0, 1-d), .88)
		shoulder := .27 * p.h * math.Exp(-1.45*d*d)
		summit = math.Max(summit, top+shoulder)
	}
	if summit > 1 {
		// Layered drainage cuts and ridges vary the rocky faces without a survey raster.
		a := (e + .49*n) * r.grain
		b := (.68*e - 1.18*n) * r.grain
		striations := 0.065*math.Pow(math.Abs(math.Sin(a*2.7+.8*math.Sin(b))), 2) +
			.034*math.Sin(b*3.4+.4*math.Sin(a)) + .030*math.Sin(a*7.1+b*2.7) + .015*math.Cos(b*12.1-a*3.3)
		summit *= 1 + striations
	}
	u, w := (e-r.west)/(r.east-r.west), (n-r.near)/(r.far-r.near)
	border := math.Min(math.Min(u, 1-u)*11, math.Min(w, 1-w)*8)
	heightScale := map[string]float64{"near": .70, "middle": .78, "far": .79}[r.palette]
	return -4 + heightScale*summit*math.Max(0, math.Min(1, border))
}

type landscape struct {
	near, far, west, east float64
	columns, rows         int
	group                 string
	height                func(float64, float64) float64
}

type rootSpot struct {
	position v
	slope    float64
}

func smoothBetween(minimum, maximum, value float64) float64 {
	t := math.Max(0, math.Min(1, (value-minimum)/(maximum-minimum)))
	return t * t * (3 - 2*t)
}

func (layer landscape) colour(e, n, h, slope float64) string {
	const tones = 24
	noise := .53 + .21*math.Sin(.024*e+.055*n)*math.Cos(.018*n-.020*e) +
		.10*math.Sin(.11*e-.053*n)*math.Cos(.073*n) + .04*math.Sin(.46*e+.31*n)
	var coverage float64
	switch layer.group {
	case "headland":
		// Gravel and lichen change continuously over the first few vertical metres.
		// Upper crags also lose their green cover as slopes steepen.
		marsh := smoothBetween(-.6, 9+4*noise, h)
		grass := smoothBetween(.64, .095, slope)
		coverage = marsh * grass * (.40 + .58*noise)
	case "foothill":
		line := 185 + 24*math.Cos(e*.009+n*.012) + 19*noise
		coverage = smoothBetween(line-68, line+115, h) * (.48 + .51*smoothBetween(2.4, .29, slope))
	default:
		line := 400 + 44*math.Sin(n*.008-e*.008) + 33*noise
		coverage = smoothBetween(line-124, line+155, h) * (.58 + .42*smoothBetween(2.0, .30, slope))
	}
	return fmt.Sprintf("%s-tone-%02d", layer.group, int(math.Round(tones*coverage)))
}

func mountRange(m mesh, layer landscape) []rootSpot {
	width := layer.columns + 1
	vertices := make([]v, width*(layer.rows+1))
	roots := make([]rootSpot, 0, len(vertices))
	const normalStep = .7
	for row := 0; row <= layer.rows; row++ {
		y := float64(row) / float64(layer.rows)
		if layer.group == "headland" {
			y = math.Pow(y, 1.62)
		}
		north := layer.near + (layer.far-layer.near)*y
		left, right := layer.west, layer.east
		if layer.group == "headland" {
			// Densify nearby visible ground while leaving a wide rendering corridor.
			left, right = math.Max(left, -.93*(north+83)), math.Min(right, .96*(north+86))
		}
		for column := 0; column <= layer.columns; column++ {
			frac := float64(column) / float64(layer.columns)
			east := left + (right-left)*frac
			n := north
			if row > 0 && row < layer.rows && column > 0 && column < layer.columns {
				jitter := .16 * (right - left) / float64(layer.columns)
				east += jitter * math.Sin(5.101*float64(column)+3.302*float64(row))
				n += .09 * (layer.far - layer.near) / float64(layer.rows) * math.Pow(max(.02, y), .35) * math.Sin(3.103*float64(column)-5.171*float64(row))
			}
			h := layer.height(east, n)
			p := point(east, n, h)
			vertices[row*width+column] = p
			dx := (layer.height(east+normalStep, n) - layer.height(east-normalStep, n)) / (2 * normalStep)
			dy := (layer.height(east, n+normalStep) - layer.height(east, n-normalStep)) / (2 * normalStep)
			length := math.Sqrt(1 + dx*dx + dy*dy)
			smoothTerrain[p] = v{-dx / length, 1 / length, dy / length}
			if h > 1.35 && h < 90 && layer.group == "headland" && math.Hypot(dx, dy) < .49 {
				roots = append(roots, rootSpot{p, math.Hypot(dx, dy)})
			}
		}
	}
	triangle := func(a, b, c v) {
		if max(a[1], b[1], c[1]) < -2.5 {
			return
		}
		mid := v{(a[0] + b[0] + c[0]) / 3, (a[1] + b[1] + c[1]) / 3, (a[2] + b[2] + c[2]) / 3}
		avg := v{}
		for _, p := range [...]v{a, b, c} {
			normal := smoothTerrain[p]
			for axis := range avg {
				avg[axis] += normal[axis]
			}
		}
		slope := math.Hypot(avg[0], avg[2]) / avg[1]
		m.tri(layer.colour(mid[0], -mid[2], mid[1], slope), a, b, c)
	}
	for row := range layer.rows {
		for column := range layer.columns {
			a := vertices[row*width+column]
			b := vertices[row*width+column+1]
			c := vertices[(row+1)*width+column+1]
			d := vertices[(row+1)*width+column]
			if (row+column)%2 == 0 {
				triangle(a, b, c)
				triangle(a, c, d)
			} else {
				triangle(a, b, d)
				triangle(b, c, d)
			}
		}
	}
	return roots
}

func writeForest(roots []rootSpot) error {
	rng := rand.New(rand.NewPCG(20261202, 186))
	rng.Shuffle(len(roots), func(i, j int) { roots[i], roots[j] = roots[j], roots[i] })
	var out bytes.Buffer
	var sizes [3]int
	limits := [3]int{4, 76, 145}
	spacing := [3]float64{6.3, 9.0, 15}
	tiers := [3]string{"demo", "quick", "clumps"}
	treeCells := map[[3]int]bool{}
	var installed []v
	for _, root := range roots {
		e, n := root.position[0], -root.position[2]
		dist := math.Hypot(e, n+23)
		if n > 790 || math.Abs(e) > .68*(n+24) || (n < 260 && e > -24 && e < 27) {
			continue
		}
		bands := .52 + .37*math.Sin(n*.047+.43*math.Sin(e*.066))*math.Cos(e*.049-n*.016)
		if bands < .52 || rng.Float64() > .70+root.slope*.22 {
			continue
		}
		tier := 1
		if dist < 120 && e < -27 {
			tier = 0
		}
		if dist >= 284 {
			tier = 2
		}
		if sizes[tier] >= limits[tier] {
			continue
		}
		cell := [3]int{int(math.Floor(e / spacing[tier])), int(math.Floor(n / spacing[tier])), tier}
		if treeCells[cell] {
			continue
		}
		treeCells[cell] = true
		name := "spruce"
		if rng.IntN(4) != 0 {
			name = "norway"
		}
		scale := .60 + .88*math.Pow(rng.Float64(), .83)
		sizes[tier]++
		number := sizes[0] + sizes[1] + sizes[2]
		forestPlant(&out, number, name, tiers[tier], scale, rng.IntN(360), root.position)
		installed = append(installed, root.position)
	}
	fmt.Printf("Native conifers by tier %v\n", sizes)
	writeCanopy(&out, roots, installed, rng)
	return os.WriteFile("native-forest.yaml", out.Bytes(), 0644)
}

func writeCanopy(out *bytes.Buffer, roots []rootSpot, installed []v, rng *rand.Rand) {
	// Count clumps and hulls per bank. A quota on each side avoids a clear
	// bank when the larger headland happens to fill the stand first.
	limits := [2][2]int{{36, 54}, {86, 114}}
	var counts [2][2]int
	for _, root := range roots {
		e, n := root.position[0], -root.position[2]
		distance := math.Hypot(e, n+23)
		if distance < 177 || distance > 850 || math.Abs(e) > .68*(n+24) || math.Abs(e) < 29 || root.position[1] < 3.1 {
			continue
		}
		bank, tier := 0, 0
		if e > 0 {
			bank = 1
		}
		detail, spacing := "clumps", 8.4
		if distance > 420 {
			tier, detail, spacing = 1, "hull", 12.5
		}
		band := math.Sin(.041*n+.86*math.Sin(e*.038)) * math.Cos(.042*e-.009*n)
		if counts[bank][tier] >= limits[bank][tier] || band < -.46 || canopyOccupied(installed, root.position, spacing) {
			continue
		}
		name := "norway"
		if rng.IntN(3) == 0 {
			name = "spruce"
		}
		counts[bank][tier]++
		forestPlant(out, len(installed)+1, name, detail, .76+.65*rng.Float64(), rng.IntN(360), root.position)
		installed = append(installed, root.position)
	}
	fmt.Printf("Additional native canopy clumps and hulls by bank %v\n", counts)
}

func canopyOccupied(installed []v, point v, spacing float64) bool {
	for _, planted := range installed {
		dx, dy := point[0]-planted[0], point[2]-planted[2]
		if dx*dx+dy*dy < spacing*spacing {
			return true
		}
	}
	return false
}

func forestPlant(out *bytes.Buffer, number int, name, detail string, scale float64, heading int, spot v) {
	// Root positions are actual imported vertices; a small burial keeps the trunk on the slope.
	fmt.Fprintf(out, "      fir-%03d: {recipe: atlas-%s, complexity: %s, seed: %d, scale: %.3f, heading: {value: %d, unit: deg}, position: {east: {value: %.4f, unit: m}, north: {value: %.4f, unit: m}, up: {value: %.4f, unit: m}}}\n", number, name, detail, 881+number*37, scale, heading, spot[0], -spot[2], spot[1]-.084)
}
func writeGLB(name string, m mesh) error {
	var data bytes.Buffer
	var views, accessors, material, primitives []map[string]any
	names := make([]string, 0, len(m))
	for k := range m {
		names = append(names, k)
	}
	slices.Sort(names)
	access := func(start, count, kind int, shape string, bounds bool, low, high v) int {
		i := len(accessors)
		views = append(views, map[string]any{"buffer": 0, "byteOffset": start, "byteLength": data.Len() - start})
		item := map[string]any{"bufferView": i, "componentType": kind, "count": count, "type": shape}
		if bounds {
			item["min"], item["max"] = low, high
		}
		accessors = append(accessors, item)
		return i
	}
	for i, key := range names {
		vertices := m[key]
		unique := make([]v, 0, len(vertices))
		ids := map[v]uint32{}
		index := make([]uint32, 0, len(vertices))
		for _, pos := range vertices {
			id, exists := ids[pos]
			if !exists {
				id = uint32(len(unique))
				ids[pos] = id
				unique = append(unique, pos)
			}
			index = append(index, id)
		}
		low, high := v{math.Inf(1), math.Inf(1), math.Inf(1)}, v{math.Inf(-1), math.Inf(-1), math.Inf(-1)}
		start := data.Len()
		for _, p := range unique {
			for axis, value := range p {
				value = float64(float32(value))
				low[axis] = math.Min(low[axis], value)
				high[axis] = math.Max(high[axis], value)
				if err := binary.Write(&data, binary.LittleEndian, float32(value)); err != nil {
					return err
				}
			}
		}
		attrs := map[string]int{"POSITION": access(start, len(unique), 5126, "VEC3", true, low, high)}
		if _, smooth := smoothTerrain[unique[0]]; smooth {
			start = data.Len()
			for _, p := range unique {
				for _, value := range smoothTerrain[p] {
					binary.Write(&data, binary.LittleEndian, float32(value))
				}
			}
			attrs["NORMAL"] = access(start, len(unique), 5126, "VEC3", false, v{}, v{})
		}
		start = data.Len()
		if err := binary.Write(&data, binary.LittleEndian, index); err != nil {
			return err
		}
		sub := access(start, len(index), 5125, "SCALAR", false, v{}, v{})
		material = append(material, map[string]any{"name": key})
		primitives = append(primitives, map[string]any{"attributes": attrs, "indices": sub, "material": i, "mode": 4})
	}
	structure := map[string]any{"asset": map[string]string{"version": "2.0", "generator": "Original alpine concept terrain by Rowan"}, "scene": 0,
		"scenes": []map[string]any{{"nodes": []int{0}}}, "nodes": []map[string]int{{"mesh": 0}},
		"meshes": []map[string]any{{"primitives": primitives}}, "materials": material, "buffers": []map[string]int{{"byteLength": data.Len()}}, "bufferViews": views, "accessors": accessors}
	manifest, err := json.Marshal(structure)
	if err != nil {
		return err
	}
	for len(manifest)%4 != 0 {
		manifest = append(manifest, ' ')
	}
	var output bytes.Buffer
	for _, item := range []uint32{0x46546c67, 2, uint32(28 + len(manifest) + data.Len()), uint32(len(manifest)), 0x4e4f534a} {
		binary.Write(&output, binary.LittleEndian, item)
	}
	output.Write(manifest)
	for _, item := range []uint32{uint32(data.Len()), 0x004e4942} {
		binary.Write(&output, binary.LittleEndian, item)
	}
	output.Write(data.Bytes())
	fmt.Printf("%s %v\n", filepath.Base(name), names)
	return os.WriteFile(name, output.Bytes(), 0644)
}

func main() {
	near := []ridge{
		{west: -205, east: 15, near: 53, far: 405, grain: .017, palette: "near", peaks: []peak{{-101, 164, 53, 98, 114}, {-66, 142, 29, 63, 83}, {-43, 192, 18, 46, 62}, {-105, 106, 24, 77, 52}, {-49, 92, 8, 43, 28}}},
		{west: -630, east: 72, near: 126, far: 1050, grain: .010, palette: "near", peaks: []peak{{-401, 651, 248, 371, 515}, {-281, 449, 181, 250, 324}, {-187, 388, 126, 209, 260}, {-81, 402, 80, 138, 208}, {-287, 267, 47, 196, 176}, {-34, 277, 22, 94, 150}}},
		{west: 5, east: 852, near: 155, far: 1180, grain: .010, palette: "near", peaks: []peak{{557, 630, 257, 374, 481}, {343, 544, 190, 303, 409}, {156, 478, 124, 183, 293}, {65, 399, 69, 106, 216}, {275, 331, 57, 197, 141}, {110, 314, 22, 112, 122}, {155, 224, 10, 111, 55}}},
	}
	foothill := ridge{west: -1590, east: 1420, near: 650, far: 2300, grain: .0049, palette: "middle", peaks: []peak{{-872, 1300, 484, 631, 664}, {-618, 1552, 381, 452, 568}, {-232, 1444, 273, 416, 519}, {77, 1387, 165, 437, 377}, {411, 1440, 302, 472, 533}, {812, 1580, 449, 609, 758}, {1220, 1402, 324, 504, 549}}}
	far := ridge{west: -2613, east: 2484, near: 1650, far: 3850, grain: .0027, palette: "far", peaks: []peak{{-1370, 2780, 732, 897, 1060}, {-881, 2940, 833, 738, 942}, {-545, 3160, 913, 704, 967}, {-140, 3180, 650, 743, 815}, {265, 3000, 788, 727, 1050}, {650, 2880, 858, 742, 1027}, {1164, 2730, 678, 830, 821}}}
	shore := func(e, n float64) float64 {
		h := -4.0
		for _, band := range near {
			h = math.Max(h, band.height(e, n))
		}
		return h
	}
	bank := mesh{}
	roots := mountRange(bank, landscape{near: 51, far: 1190, west: -633, east: 852, columns: 253, rows: 258, group: "headland", height: shore})
	if err := writeGLB("tarn-headlands.glb", bank); err != nil {
		panic(err)
	}
	first := mesh{}
	mountRange(first, landscape{near: foothill.near, far: foothill.far, west: foothill.west, east: foothill.east, columns: 287, rows: 155, group: "foothill", height: foothill.height})
	if err := writeGLB("tarn-foothills.glb", first); err != nil {
		panic(err)
	}
	second := mesh{}
	mountRange(second, landscape{near: far.near, far: far.far, west: far.west, east: far.east, columns: 306, rows: 184, group: "summit", height: far.height})
	if err := writeGLB("tarn-summits.glb", second); err != nil {
		panic(err)
	}
	if err := writeForest(roots); err != nil {
		panic(err)
	}
}
