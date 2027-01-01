const standing = [
    '.....AAAAAA.....',
    '....ACCCCCCA....',
    '...ACDDCCCCCA...',
    '..ACDDCCCCCCCA..',
    '..ACCCCCCCCCCA..',
    '.ACCCACCCCACCCA.',
    '.ACCCACCCCACCCA.',
    'ACCEECCCCCCEECCA',
    'ACCCCCCAACCCCCCA',
    'ABCCCCCCCCCCCCBA',
    '.ABBBBBBBBBBBBA.',
    '..AAAAAAAAAAAA..',
]
const slime = {
  stand: standing,
  sit: ['................', '................', ...standing.slice(0, 7),
    'AACEECCAACCEECAA', 'ABBBBBBBBBBBBBBA', '.AAAAAAAAAAAAAA.'],
  sleep: ['................', '................', '................', '................',
    '....AAAAAAAA....', '..AACDDCCCCCAA..', '.ACDDCCCCCCCCCA.', 'ACCCAACCCCAACCCA',
    'ACCEECCCCCCEECCA', 'ABCCCCCAACCCCCBA', '.ABBBBBBBBBBBBA.', '..AAAAAAAAAAAA..'],
  dance: [...standing.slice(0, 5), 'AACCACCCCCCAACAA', 'ACCAACCCCCCAACCA',
    'AAEECCCAACCCEEAA', '.ACCCCAAAACCCCA.', ...standing.slice(9)],
}

const blank = '................'
const robotHead = [
  '.......EE.......',
  '.......AA.......',
  '...AAAAAAAAAA...',
  '..ACCCCCCCCCCA..',
  '.BAAAAAAAAAAAAB.',
  '.BAADDDAADDDAAB.',
  '..AAAAAAAAAAAA..',
  '...ABBBBBBBBA...',
]
const robot = {
  stand: [...robotHead, '..BACCCEECCCAB..', '..BABBCCCCBBAB..', '....AAABBAAA....', '...ABBA..ABBA...'],
  sit: [blank, ...robotHead, '..BACCCEECCCAB..', '...ABBBAABBBA...', '..ABBBBAABBBBA..'],
  sleep: [blank, blank, blank, blank, '...AAAAAAAAAA...', '..ACCCCCCCCCCA..',
    '.BAAAAAAAAAAAAB.', '.BAABBAAAABBAAB.', '..AAAAAAAAAAAA..', '...ABBBBBBBBA...', '..ABCCCEECCCBA..', '...AAAAAAAAAA...'],
  dance: [...robotHead.slice(0, 4), 'DBAAAAAAAAAAAABD', 'ABAADDDAADDDAABA',
    '.BAAAAAAAAAAAAB.', '..BABBBBBBBBAB..', '...ACCCEECCCA...', '...ABBCCCCBBA...', '....AAABBAAA....', '...ABBA..ABBA...'],
}

const hood = [
  '......AAAA......',
  '....AACCCCAA....',
  '...ACDDCCCCCA...',
  '..ACDCCCCCCCCA..',
  '..ACCCCCCCCCCA..',
]
const face = ['..ACCAACCAACCA..', '..ACCAACCAACCA..', '..ACEECCCCEECA..']
const trail = ['.ABCCCCCCCCCCBA.', '.ABBBCCAACCBBBA.', '.AA..AA..AA..AA.']
const ghost = {
  stand: [...hood, ...face, '.ACCCCCAACCCCCA.', ...trail],
  sit: [blank, blank, ...hood, ...face, '.ABBCCCCCCCCBBA.', '..AAAAAAAAAAAA..'],
  sleep: [blank, blank, blank, blank, ...hood.slice(1), '..ACAACCCCAACA..',
    '.ACCEECCCCEECCA.', '.ABBBBCCCCBBBBA.', '..AAAAAAAAAAAA..'],
  dance: [...hood, '..ACACACCACACA..', 'AACCCCCCCCCCCCAA',
    'ACACEECCCCEECACA', '.ACCCCCAACCCCCA.', ...trail],
}

export const styles = ['short', 'bob', 'ponytail'] as const
export type HairStyle = typeof styles[number]
export const hairColors = ['dark', 'copper', 'silver'] as const
export type HairColor = typeof hairColors[number]
const hairPaint = {
  dark: ['#493350', '#81678c'], copper: ['#ad4732', '#ff9557'], silver: ['#9696bb', '#f3f5ff'],
}

function humanFrames(style: HairStyle) {
  const top = [
    '.....AAAAAA.....', '....AMMLLLLA....', '...AMMLLLLLLA...', '...ALLNNLLNLA...',
  ]
  const sides = style === 'bob'
    ? ['...ALNANNANLA...', '...ALNNNNNNLA...', '...ALAENNEALA...']
    : ['...AANANNANAA...', '....ANNNNNNA....', '.....AENNEA.....']
  if (style === 'ponytail') {
    top[0] = '...AAAAAAAA.....'
    top[1] = '..ALAMMLLLLA....'
    top[2] = '.ALAMMLLLLLLA...'
    top[3] = '.ALALLNNLLNLA...'
    sides[0] = '.AAAANANNANAA...'
  }
  const head = [...top, ...sides]
  return {
    stand: [...head, '....ACCDDCCA....', '...ANBCCCCBNA...', '....ABBBBBBA....', '.....AA..AA.....', '....AAA..AAA....'],
    sit: [blank, ...head, '....ACCDDCCA....', '...ANBCCCCBNA...', '....ABBBBBBA....', '...AAAA..AAAA...'],
    sleep: [blank, blank, ...top, '...ALAANNAALA...', sides[1], sides[2], '....ACCDDCCA....', '...ANNCCCCNNA...', '....AAAAAAAA....'],
    dance: [...head, '..ANACCDDCCANA..', '...AABCCCCBAA...', '....ABBBBBBA....', '....AA...AAA....', '...AAA....AA....'],
  }
}

export const kinds = ['slime', 'robot', 'ghost', 'human'] as const
export type AvatarKind = typeof kinds[number]
export const frames = { slime, robot, ghost, human: humanFrames('short') }
export function artwork(kind: AvatarKind, style: HairStyle = 'short') {
  return kind === 'human' ? humanFrames(style) : frames[kind]
}
export function inks([shadow, light]: [string, string], hair: HairColor = 'dark'): Record<string, string> {
  return { L: hairPaint[hair][0], M: hairPaint[hair][1], N: '#ffd0a5', F: '#ffe990', G: '#ffa532', H: '#fff6df', I: '#166843', J: '#94f971', K: '#9d2351', A: '#251939', B: shadow, C: light, D: '#fffde3', E: '#ff869d' }
}

export const hats = ['bare', 'crown', 'sprout', 'bow'] as const
export type Hat = typeof hats[number]
const ornaments = {
  crown: ['...F...FF...F...', '...GF.FGGF.FG...', '...GFGFGGFGFG...', '....GGHHGGGG....', '....AAAAAAAA....'],
  sprout: ['...III....III...', '...IJJI..IJJI...', '.....IJIIJI.....', '.......II.......', '.......II.......'],
  bow: ['....KK....KK....', '...KEEKKKKEEK...', '...KKEEHHEEKK...', '...KEEKKKKEEK...', '....KK....KK....'],
}

// Keep the feet at the same baseline when changing headwear or pose.
export function dressed(rows: string[], hat: Hat) {
  const result = [blank, blank, blank, blank, ...rows]
  if (hat === 'bare') return result
  const top = rows.findIndex(row => row !== blank)
  ornaments[hat].forEach((layer, i) => {
    result[top + i] = [...layer].map((p, x) => p === '.' ? result[top + i][x] : p).join('')
  })
  return result
}
