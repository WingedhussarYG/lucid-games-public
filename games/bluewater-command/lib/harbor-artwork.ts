import source from './harbor-artwork-data.json';

export type HarborAtlas={src:string;width:number;height:number};
export type HarborShipArt={atlas:string;frame:[number,number,number,number];waterline:number;widthPercent:number;waterlineProfile?:number[]};
export type HarborPortArt={src:string;thumbnail?:string;waterline:number;light:string;reflection?:number};
type Artwork={atlases:Record<string,HarborAtlas>;ships:Record<string,HarborShipArt>;ports:Record<string,HarborPortArt>};
export const HARBOR_ARTWORK=source as unknown as Artwork;

export function harborArtwork(shipId:string,portId:string){
 const ship=HARBOR_ARTWORK.ships[shipId],port=HARBOR_ARTWORK.ports[portId];
 const atlas=ship&&HARBOR_ARTWORK.atlases[ship.atlas];
 return ship&&port&&atlas?{ship,port,atlas}:null;
}
