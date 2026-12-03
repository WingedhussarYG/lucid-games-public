export type MapView={zoom:number;focus:{x:number;y:number}};
export function clampMapView(view:MapView):MapView{
 const zoom=Math.max(1,Math.min(4,view.zoom)),x=500/zoom,y=365/zoom;
 return {zoom,focus:{x:Math.max(x,Math.min(1000-x,view.focus.x)),y:Math.max(y,Math.min(730-y,view.focus.y))}};
}
export function zoomMapAt(view:MapView,zoom:number,point=view.focus):MapView{
 const next=Math.max(1,Math.min(4,zoom)),ratio=view.zoom/next;
 return clampMapView({zoom:next,focus:{x:point.x+(view.focus.x-point.x)*ratio,y:point.y+(view.focus.y-point.y)*ratio}});
}
