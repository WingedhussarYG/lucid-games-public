package main

// Regional deck fittings distinguish boats that share a hull. The choices are
// art direction, not a reconstruction of the equipment of a particular wreck.
// Stations run from the stern (-1) to the bow (+1), along the actual gunwale.
type deckFitting uint8

const (
	steeringSweep deckFitting = iota
	ropeFenders
	paddleRack
	wovenScreen
	mooringBitts
	coiledHawser
	lashRails
	rolledAwning
	raisedSeat
)

type boatOutfit struct {
	gear    deckFitting
	station float64
	pair    bool
}

// Keep these out of the centre lane on transports and off the stone engine's
// firing arc. Side fittings sit on the near rail or on both gunwales.
var boatOutfits = map[string]boatOutfit{
	// Cog and lateen-rigged coasts.
	"england":   {mooringBitts, .47, true},
	"bohemia":   {lashRails, -.27, true},
	"eastrome":  {steeringSweep, -.7, true},
	"gothia":    {paddleRack, -.29, false},
	"caliphate": {rolledAwning, -.44, true},
	"comuni":    {ropeFenders, -.36, true},
	"sicily":    {coiledHawser, .42, false},
	"armenia":   {mooringBitts, -.45, true},
	"georgia":   {lashRails, .42, true},
	"osman":     {wovenScreen, -.37, true},
	"castile":   {mooringBitts, .53, true},
	"portugal":  {coiledHawser, .32, true},
	"eranshahr": {steeringSweep, -.73, false},
	"maghreb":   {lashRails, -.38, true},
	"abyssinia": {wovenScreen, -.55, false},
	"rajput":    {rolledAwning, .37, true},

	// Oarboats of the North Sea, the Baltic and inland rivers.
	"gaels":     {steeringSweep, -.69, false},
	"denmark":   {lashRails, .34, true},
	"heptarchy": {raisedSeat, -.57, false},
	"norse":     {paddleRack, -.31, true},
	"rusnorse":  {ropeFenders, .4, true},
	"hungary":   {ropeFenders, -.39, false},
	"slavia":    {steeringSweep, -.73, true},
	"lithuania": {raisedSeat, .47, true},
	"bulgaria":  {paddleRack, .27, true},
	"kipchaks":  {wovenScreen, -.48, true},
	"timurid":   {rolledAwning, .3, true},

	// Long river craft, sailing junks and battens.
	"zhongyuan":    {mooringBitts, .63, true},
	"ulus":         {coiledHawser, -.36, false},
	"daiviet":      {steeringSweep, -.57, true},
	"jurchen_jin":  {paddleRack, -.4, false},
	"khitan_liao":  {wovenScreen, -.41, true},
	"shuhan":       {rolledAwning, -.28, true},
	"caowei":       {lashRails, -.24, true},
	"dongwu":       {ropeFenders, -.35, true},
	"nihon":        {mooringBitts, .68, true},
	"yamato_court": {raisedSeat, -.49, false},
	"goguryeo":     {paddleRack, -.38, true},
	"baekje":       {steeringSweep, -.69, true},
	"silla":        {lashRails, -.32, true},
	"irrawaddy":    {steeringSweep, -.66, true},
	"angkor_realm": {raisedSeat, -.49, true},
	"siam_realm":   {lashRails, -.22, true},
	"nusantara":    {paddleRack, .18, true},

	// Indian Ocean and river shipping.
	"hindsultan": {wovenScreen, .47, true},
	"bengal":     {rolledAwning, -.37, true},
	"tamil":      {steeringSweep, -.72, true},
	"paurava":    {raisedSeat, .52, false},

	// Dugouts keep their original paddlers and paddling stroke.
	"mexica":      {raisedSeat, -.54, true},
	"maya_cities": {wovenScreen, -.46, true},
	"arauco":      {paddleRack, -.33, true},
	"zipa":        {rolledAwning, -.36, false},
	"tupinamba":   {steeringSweep, -.66, false},
	"hunnic":      {lashRails, -.32, true},

	// Ancient Mediterranean fleets.
	"achaemenid": {wovenScreen, -.4, true},
	"ashur":      {lashRails, -.27, true},
	"phoenicia":  {steeringSweep, -.69, true},
	"athens":     {steeringSweep, -.67, true},
	"makedon":    {raisedSeat, -.46, true},
	"hellas":     {mooringBitts, -.39, true},
	"hatti":      {paddleRack, -.42, false},
}

func fitBoat(m *Mesh, h *hull, st *ArtStyle, pc RGB) {
	kit, ok := boatOutfits[st.Civ]
	if !ok {
		return
	}
	old := m.SetMat(MatPlank)
	defer m.SetMat(old)
	edge := h.wood.Scale(.61)
	board := h.wood.Mix(hexc(0xd4ac70), .45)
	rope := hexc(0xd5bc88)
	mat := st.Cloth.Mix(hexc(0xf6d69a), .48)
	for _, sd := range []float64{1, -1} {
		if sd < 0 && !kit.pair {
			break
		}
		m.Begin(1)
		m.SetMat(MatPlank)
		// Offset from the gunwale in local rail coordinates. Rail fittings
		// follow the sheer rather than floating over the tapered ends.
		at := func(dt, off, dz float64) V3 {
			return h.pt(kit.station+dt, sd, 0).Add(v3(0, sd*off, dz))
		}
		switch kit.gear {
		case steeringSweep:
			// Quarter rudder with its inboard handle and broad immersed blade.
			p, q := at(.16, -.069, .109), at(-.184, .088, -h.H-.034)
			m.Rod(p, q, .011, .009, 5, edge)
			m.Rod(at(0, 0, -.041), at(0, .018, .054), .014, .013, 5, board)
			m.Rod(at(0, -.009, .029), at(0, .041, .029), .01, .01, 5, rope)
			mid := lerp3(p, q, .61)
			m.Face(board, mid.Add(v3(-.032, 0, 0)), mid.Add(v3(.032, 0, 0)), q.Add(v3(.046, 0, 0)), q.Add(v3(-.046, 0, 0)))
		case ropeFenders:
			for _, t := range []float64{-.15, 0, .15} {
				m.SetMat(MatCloth)
				a, b := at(t, -.011, .025), at(t, .027, -.035)
				m.Rod(a, b, .007, .007, 4, rope)
				m.Ellipsoid(b.Add(v3(0, 0, .022)), b.Add(v3(0, 0, -.061)), .027, 5, mat)
				m.Rod(b.Add(v3(0, 0, -.014)), b.Add(v3(0, 0, -.026)), .028, .028, 6, edge)
			}
		case paddleRack:
			for i := 0; i < 2; i++ {
				z := .021 + float64(i)*.031
				a, b, c := at(-.26, -.022, z), at(.1, -.022, z), at(.265, -.019, z)
				m.Rod(a, b, .008, .008, 4, edge)
				m.Face(board, b.Add(v3(0, -.011, 0)), b.Add(v3(0, .011, 0)), c.Add(v3(0, .025, 0)), c.Add(v3(0, -.025, 0)))
			}
			for _, t := range []float64{-.16, .06} {
				m.Rod(at(t, -.024, -.012), at(t, -.024, .077), .011, .011, 4, rope)
			}
		case wovenScreen:
			m.SetMat(MatThatch)
			for i := 0; i < 4; i++ {
				z := .025 * float64(i)
				m.Face(ternRGB(i%2 == 0, mat, mat.Scale(.81)), at(-.174, 0, z), at(.174, 0, z), at(.174, 0, z+.025), at(-.174, 0, z+.025))
			}
			for _, t := range []float64{-.174, 0, .174} {
				m.Rod(at(t, 0, -.023), at(t, 0, .115), .009, .008, 4, edge)
			}
			m.Rod(at(-.174, 0, .103), at(.174, 0, .103), .01, .01, 5, pc)
		case mooringBitts:
			for _, t := range []float64{-.071, .071} {
				m.Rod(at(t, -.028, -.048), at(t, -.028, .089), .018, .016, 5, edge)
			}
			m.Rod(at(-.127, -.028, .062), at(.127, -.028, .062), .015, .015, 5, board)
			m.SetMat(MatCloth)
			m.Rod(at(-.071, -.026, .014), at(.071, -.026, .044), .01, .01, 4, rope)
			m.Rod(at(-.071, -.026, .044), at(.071, -.026, .014), .01, .01, 4, rope)
		case coiledHawser:
			m.SetMat(MatCloth)
			p := at(0, -.046, .025)
			// The open centre of the coil faces outboard.
			axis := v3(0, sd, 0)
			m.LatheAxis(p, axis, .046, [][2]float64{{0, .059}, {.24, .068}, {.48, .063}, {.75, .068}, {1, .057}, {1, .03}, {0, .03}}, 9, rope, false)
			m.Rod(at(0, -.038, -.042), at(0, -.038, .066), .013, .013, 4, edge)
			m.Rod(at(0, -.04, .027), at(0, .016, .027), .01, .01, 4, board)
		case lashRails:
			for i := 0; i <= 4; i++ {
				t := -.22 + float64(i)*.11
				m.Rod(at(t, 0, -.031), at(t, 0, .071), .008, .008, 4, edge)
				if i < 4 {
					m.Rod(at(t, 0, .06), at(t+.11, 0, .06), .01, .01, 4, board)
					m.Rod(at(t, 0, .057), at(t+.11, 0, -.004), .005, .005, 3, rope)
				}
			}
		case rolledAwning:
			m.SetMat(MatCloth)
			a, b := at(-.215, -.027, .035), at(.215, -.027, .035)
			m.Rod(a, b, .035, .035, 7, mat)
			for i := 0; i < 3; i++ {
				t := .14 + float64(i)*.36
				m.Rod(lerp3(a, b, t-.036), lerp3(a, b, t+.036), .037, .037, 6, edge)
			}
		case raisedSeat:
			for _, t := range []float64{-.115, .115} {
				m.Rod(at(t, -.031, -.045), at(t, -.031, .08), .012, .012, 4, edge)
				m.Rod(at(t, -.095, -.045), at(t, -.095, .047), .009, .009, 4, edge)
			}
			m.Face(board, at(-.142, -.024, .047), at(.142, -.024, .047), at(.142, -.103, .047), at(-.142, -.103, .047))
			m.Rod(at(-.14, -.028, .079), at(.14, -.028, .079), .012, .012, 4, pc.Mix(board, .42))
		}
	}
}
