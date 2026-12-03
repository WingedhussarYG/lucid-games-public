package main

import "github.com/hajimehoshi/ebiten/v2"

const orvaneFlowSrc = `//kage:unit pixels
package main
var Time float
func Fragment(dst vec4, src vec2, clr vec4) vec4 {
	p := floor(src-0.5)+0.5
	uv := fract(src-0.5)
	c := mix(mix(imageSrc0At(p), imageSrc0At(p+vec2(1,0)), uv.x), mix(imageSrc0At(p+vec2(0,1)), imageSrc0At(p+vec2(1,1)), uv.x),uv.y)
	mask := smoothstep(0.075,0.33,min(c.g,c.b)-c.r)
	q := (src-imageSrc0Origin())/imageSrc0Size()
	wave := fract(q.y*4.1+abs(q.x-0.5)*1.75+0.07*sin(q.x*43.0+q.y*15.0)-Time*0.48)
	crest := smoothstep(0.58,0.90,wave)*(1.0-smoothstep(0.92,1.0,wave))
	c.rgb = mix(c.rgb, min(vec3(c.a), c.rgb*(0.70+0.43*crest)+vec3(0.22,0.65,0.56)*crest*c.a),mask)
	return c
}`

var orvaneFlowShader *ebiten.Shader

func (r *Renderer) drawOrvaneTemple(dst *ebiten.Image, sp *Sprite, d spireDraw, zb int, x, y float64) {
	if orvaneFlowShader == nil {
		var err error
		orvaneFlowShader, err = ebiten.NewShader([]byte(orvaneFlowSrc))
		if err != nil {
			panic(err)
		}
	}
	sx, sy := r.ToScreen(x, y, 0)
	f := r.S / zoomBuckets[zb]
	op := ebiten.DrawRectShaderOptions{}
	op.Images[0] = sp.Img
	op.GeoM.Translate(-sp.AX, -sp.AY)
	op.GeoM.Scale(f, f)
	op.GeoM.Translate(sx, sy)
	op.Uniforms = map[string]any{"Time": float32(r.clock) + float32(d.s.x+d.s.y)*.13}
	dst.DrawRectShader(sp.W, sp.H, orvaneFlowShader, &op)
}
