export interface PixelArt {
  palette: Record<string, string>;
  rows: string[];
}

/** A warm 24×12 pixel sunset for hero cards and the settings sidebar. */
export const SUNSET: PixelArt = {
  palette: {
    '1': '#1B1035',
    '2': '#2E1A55',
    '3': '#4B2A78',
    '4': '#7A3A8E',
    '5': '#C2508A',
    '6': '#FF7E6B',
    '7': '#FFB65C',
    '8': '#FFE9A8',
    '9': '#160F2A',
    a: '#2A1848',
    b: '#3D2463',
    w: '#FFF6E9'
  },
  rows: [
    '111111111111111111111111',
    '11w1111111111111111w1111',
    '111111111181111111111111',
    '222222222222222222222222',
    '222222227777772222222222',
    '333333377777777333333333',
    '333333777888777333333333',
    '444444777888777444444444',
    '555555557777775555555555',
    '666666666666666666666666',
    '99aa99999aaaa9999aa99999',
    '99999aaa9999999aaa999999'
  ]
};

/** Tiny 8×8 flower mark used as a sticker. */
export const FLOWER: PixelArt = {
  palette: {
    p: '#FF6B57',
    y: '#FFD166',
    k: '#1B1420',
    c: '#FFF6E9'
  },
  rows: [
    '.pp..pp.',
    'pppppppp',
    'ppyccypp',
    '.pyccyp.',
    'ppykkypp',
    'pppppppp',
    '.pp..pp.',
    '........'
  ]
};
