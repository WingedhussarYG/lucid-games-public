package main

import (
	"fmt"
	"os"
	"testing"
)

// 개발용: 문명별 양식 값(벽·지붕·옷·투구·복식·배 양식 등)을 TSV로 뽑는다. 비슷한 문명 찾기·고증 검토용.
//
//	REALMS_DUMP_STYLES=docs/civstyles.tsv go test -run TestDumpStyles .
func TestDumpStyles(t *testing.T) {
	path := os.Getenv("REALMS_DUMP_STYLES")
	if path == "" {
		t.Skip("REALMS_DUMP_STYLES 경로를 주면 표를 쓴다")
	}
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	hx := func(c RGB) string {
		return fmt.Sprintf("%02x%02x%02x", int(c.R*255+0.5), int(c.G*255+0.5), int(c.B*255+0.5))
	}
	fmt.Fprintln(f, "civ\tname\tancient\tart\troofK\tpitch\twall\tstone\twood\troof\troof2\ttrim\taccent\tcloth\ttunic\tpants\tmetal\tskin\thelm\tvilhat\tshieldK\tfeat\thouse\tcap\tkeep\temblem\temcol\tcostume\tshipArch\tsail\tsailEm\tband\twallM\tstoneM\troofM\tupturn")
	for _, c := range GD.Civs {
		st := styleOf(c)
		fmt.Fprintf(f, "%s\t%s\t%d\t%s\t%d\t%.2f\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%d\t%d\t%d\t%x\t%d\t%d\t%d\t%d\t%s\t%d\t%d\t%s\t%d\t%s\t%d\t%d\t%d\t%.2f\n",
			c.Key, c.Name, c.Ancient, c.Art, st.RoofK, st.Pitch, hx(st.Wall), hx(st.Stone), hx(st.Wood), hx(st.Roof), hx(st.Roof2), hx(st.Trim), hx(st.Accent),
			hx(st.Cloth), hx(st.Tunic), hx(st.Pants), hx(st.Metal), hx(st.Skin), st.Helm, st.VilHat, st.ShieldK, st.Feat, st.House, st.Cap, st.Keep,
			st.Emblem, hx(st.EmCol), costumeOf(st), shipArchOf(st), hx(st.Sail), st.SailEm, hx(st.Band), st.WallM, st.StoneM, st.RoofM, st.Upturn)
	}
}
