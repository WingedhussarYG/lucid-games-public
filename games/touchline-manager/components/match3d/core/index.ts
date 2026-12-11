// match3d core: a small staged-3D kit shared by the management games. Nothing in this folder knows a sport.
//
// To use it in another game, copy the whole match3d/core folder (three.js r170 is vendored inside, MIT) and write
// a director for the sport next to it:
//   1. venue   = buildVenue({length,width,bands,paint})      field, boards, stands, crowd
//   2. figures = new FigureSet(count)                        players and officials; setLook() once, then per frame
//                                                            set x/z/yaw and fill poses[i] with motion.ts functions
//   3. stage   = new Stage({container,shots,camera,frame})   renderer, loop, quality steps, give-up, dispose
//   4. in frame(dt,time): move the figures from the simulation's own data, figures.commit(), set stage.focusX/Z
// Load it with a dynamic import (see ../loader.ts) so the main bundle stays unchanged for players who keep the 2D view.
export {Stage,TIERS,type StageOptions} from './stage';
export {FigureSet,type FigureLook} from './figures';
export {buildVenue,type FieldSpec,type Venue} from './field';
export {CameraRig,type Shot,type ShotMaker} from './camera';
export {PerfMonitor} from './perf';
export * as motion from './motion';
export {P,newPose,blend,type Pose} from './motion';
export * as THREE from './three';
