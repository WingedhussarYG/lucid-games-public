// A true top-down view rotates the bow-up illustration without foreshortening.
// Preserve the hull's length and beam at every bearing, including diagonals.
export function sailingShipView(heading:number){
 const rotation=heading+Math.PI/2,a=Math.cos(rotation),b=Math.sin(rotation);
 return {a,b,c:-b,d:a};
}
