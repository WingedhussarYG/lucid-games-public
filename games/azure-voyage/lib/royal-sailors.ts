import type {Origin} from './sailor-origins.ts';

// Appended IDs preserve existing saves. Companion roles are gameplay adaptations.
// Historical biographies and references: docs/royal-sailors-sources.json.
export const royalSailors:(Origin&{name:string;effect:number;cost:number;portrait:number;elite:false})[]=[
  {
    "name": "휘렘 술탄",
    "origin": "오스만",
    "gender": "여성",
    "historical": true,
    "bio": "술레이만 1세의 황후로, 외교 서신과 자선 사업에 관여한 오스만 궁정의 실력자.",
    "countries": [
      "튀르키예",
      "이집트"
    ],
    "cities": [
      "이스탄불",
      "알렉산드리아"
    ],
    "effect": 6,
    "cost": 7800,
    "portrait": 800,
    "elite": false
  },
  {
    "name": "표트르 1세",
    "origin": "러시아",
    "gender": "남성",
    "historical": true,
    "bio": "러시아 해군을 육성하고 상트페테르부르크를 건설한 개혁 군주.",
    "countries": [
      "러시아"
    ],
    "cities": [
      "상트페테르부르크",
      "아르한겔스크"
    ],
    "effect": 7,
    "cost": 9000,
    "portrait": 801,
    "elite": false
  },
  {
    "name": "사피예 술탄",
    "origin": "오스만",
    "gender": "여성",
    "historical": true,
    "bio": "메흐메트 3세의 모후로, 베네치아와 잉글랜드를 상대로 외교 활동을 펼쳤다.",
    "countries": [
      "튀르키예",
      "이집트"
    ],
    "cities": [
      "이스탄불",
      "알렉산드리아"
    ],
    "effect": 1,
    "cost": 7600,
    "portrait": 802,
    "elite": false
  },
  {
    "name": "쾨셈 술탄",
    "origin": "오스만",
    "gender": "여성",
    "historical": true,
    "bio": "오스만의 모후이자 섭정으로, 어린 술탄들을 대신해 국정을 이끌었다.",
    "countries": [
      "튀르키예"
    ],
    "cities": [
      "이스탄불"
    ],
    "effect": 6,
    "cost": 8200,
    "portrait": 803,
    "elite": false
  },
  {
    "name": "크리스티나 여왕",
    "origin": "스웨덴",
    "gender": "여성",
    "historical": true,
    "bio": "학문과 예술을 후원하고 유럽의 지식인들과 교류한 스웨덴 여왕.",
    "countries": [
      "스웨덴"
    ],
    "cities": [
      "스톡홀름"
    ],
    "effect": 3,
    "cost": 8000,
    "portrait": 804,
    "elite": false
  },
  {
    "name": "안 도트리슈",
    "origin": "프랑스",
    "gender": "여성",
    "historical": true,
    "bio": "프랑스 왕비이자 루이 14세의 모후로, 아들의 어린 시절 섭정을 맡았다.",
    "countries": [
      "프랑스"
    ],
    "cities": [
      "마르세유",
      "보르도"
    ],
    "effect": 6,
    "cost": 7800,
    "portrait": 805,
    "elite": false
  },
  {
    "name": "누르 자한",
    "origin": "인도",
    "gender": "여성",
    "historical": true,
    "bio": "교역과 예술 후원에 힘쓰며 궁정 정치에 영향력을 행사한 무굴 황후.",
    "countries": [
      "인도"
    ],
    "cities": [
      "수라트",
      "고아"
    ],
    "effect": 1,
    "cost": 8400,
    "portrait": 806,
    "elite": false
  },
  {
    "name": "자하나라 베굼",
    "origin": "인도",
    "gender": "여성",
    "historical": true,
    "bio": "샤 자한의 장녀로, 왕실 인장을 관리하고 건축·종교 사업을 후원한 무굴 공주.",
    "countries": [
      "인도"
    ],
    "cities": [
      "수라트",
      "콜카타"
    ],
    "effect": 3,
    "cost": 8000,
    "portrait": 807,
    "elite": false
  },
  {
    "name": "샤 자한",
    "origin": "인도",
    "gender": "남성",
    "historical": true,
    "bio": "타지마할을 발주하고 무굴 건축과 궁정 예술을 후원한 황제.",
    "countries": [
      "인도"
    ],
    "cities": [
      "수라트",
      "뭄바이"
    ],
    "effect": 7,
    "cost": 8600,
    "portrait": 808,
    "elite": false
  }
];
