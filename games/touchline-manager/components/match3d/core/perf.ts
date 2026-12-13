// Watches the frame rate and asks for less detail when the device cannot keep up; when even the lowest
// quality step is too slow it requests the final pixel budget.
export type PerfOptions={
 /** Number of quality steps (0 = best). */
 tiers:number;
 /** Step down when the average stays below this many frames per second … */
 lowFps?:number;
 /** … for this many seconds. */
 lowSeconds?:number;
 /** At the lowest step, limit pixel count below this rate … */
 failFps?:number;
 /** … for this many seconds. */
 failSeconds?:number;
 /** false only measures: the quality step never changes and the view is never given up (tests, screenshots). */
 adapt?:boolean;
 onTier:(tier:number)=>void;onFail:()=>void;
};
export class PerfMonitor{
 tier:number;fps=0;
 private o:Required<PerfOptions>;private frames=0;private span=0;private bad=0;private warm=1.2;private failed=false;
 constructor(options:PerfOptions,start=0){this.o={lowFps:42,lowSeconds:3,failFps:20,failSeconds:4,adapt:true,...options};this.tier=Math.max(0,Math.min(options.tiers-1,start));}
 /** Call once per rendered frame with the real time since the previous one (seconds). */
 frame(dt:number){
  // a long gap is a hidden tab or a stalled page, not slow drawing
  if(dt>.5){this.frames=0;this.span=0;this.warm=.6;return;}
  if(this.warm>0){this.warm-=dt;return;}
  this.frames++;this.span+=dt;if(this.span<1)return;
  this.fps=this.frames/this.span;const seconds=this.span;this.frames=0;this.span=0;
  const last=this.tier>=this.o.tiers-1,limit=last?this.o.failFps:this.o.lowFps,need=last?this.o.failSeconds:this.o.lowSeconds;
  if(this.fps>=limit||!this.o.adapt){this.bad=0;return;}
  this.bad+=seconds;if(this.bad<need||this.failed)return;
  this.bad=0;
  if(last){this.failed=true;this.o.onFail();}else{this.tier++;this.warm=1;this.o.onTier(this.tier);}
 }
 /** After a pause (hidden tab, off-screen canvas) the next frames do not count. */
 resume(){this.bad=0;this.frames=0;this.span=0;this.warm=.6;}
}
