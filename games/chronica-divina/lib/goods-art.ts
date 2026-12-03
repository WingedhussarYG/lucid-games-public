// Extra commodity IDs 6–89 retain their saved-game order.
// Each generated sheet contains six independently illustrated products.
const sheets = [
 {"src": "/goods-expanded-01.webp", "width": 1536, "height": 1024},
 {"src": "/goods-expanded-02.webp", "width": 1536, "height": 1024},
 {"src": "/goods-expanded-03.webp", "width": 1536, "height": 1024},
 {"src": "/goods-expanded-04.webp", "width": 1536, "height": 1024},
 {"src": "/goods-expanded-05.webp", "width": 1536, "height": 1024},
 {"src": "/goods-expanded-06.webp", "width": 1536, "height": 1024},
 {"src": "/goods-expanded-07.webp", "width": 1536, "height": 1024},
 {"src": "/goods-expanded-08.webp", "width": 1536, "height": 1024},
 {"src": "/goods-expanded-09.webp", "width": 1536, "height": 1024},
 {"src": "/goods-expanded-10.webp", "width": 1536, "height": 1024},
 {"src": "/goods-expanded-11.webp", "width": 1536, "height": 1024},
 {"src": "/goods-expanded-12.webp", "width": 1536, "height": 1024},
 {"src": "/goods-expanded-13.webp", "width": 1536, "height": 1024},
 {"src": "/goods-expanded-14.webp", "width": 1536, "height": 1024},
 ] as const;
export function expandedGoodsSprite(index:number){
 const offset=index-6;
 if(!Number.isInteger(offset)||offset<0||offset>=sheets.length*6)return null;
 const sheet=sheets[Math.floor(offset/6)];
 return {...sheet,tile:offset%6};
}
