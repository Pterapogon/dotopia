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

const foxEars = [
  '..AA........AA..',
  '..ACA.AAAA.ACA..',
  '..AEAACCCCAAEA..',
  '..ACCCCCCCCCCA..',
]
const foxFace = ['..ACCACCCCACCA..', '.ADDECDAADCEDDA.', '..ABDDDDDDDDBA..', '....AABBBBAA....']
const fox = {
  stand: [...foxEars, ...foxFace, '....ACCDDCCA.ADA', '....ABCDDCBAADDA', '....ABBBBBBABBA.', '....AAA..AAA....'],
  sit: [blank, ...foxEars, ...foxFace, '....ACCDDCCA....', '...ABBBBDDDCCCA.', '...AAAAAAAAAAA..'],
  sleep: [blank, blank, blank, ...foxEars, '..ACAACCCCAACA..', '.ADDCCDAADCCDDA.',
    '..ABDDDDDDDDBA..', '..ACCCBBBDDDCA..', '...AAAAAAAAAA...'],
  dance: [...foxEars, '..ACACACCACACA..', '.ADDCCDAADCCDDA.', '..ABDDDDDDDDBA..', '.ABBAABBBBAABBA.',
    '..AACCDDDDCCAA..', '....ABCDDCBA.ADA', '...AABBBBBBABBA.', '...AAA...AAA....'],
}

const horns = ['..A..........A..', '..ADA.AAAA.ADA..', '...ABACCCCABA...', '...ACCCCCCCCA...']
const snout = ['...ACBDDDDBCA...', '...ABDADDADBA...', '....AADBBDAA....']
const dragon = {
  stand: [...horns, '...ACACCCCACA...', ...snout,
    'AA..ABCDDCBA..AA', 'ACAAACDDDDCAAACA', 'ABBAABBDDBBAABBA', '.AA.AAA..AAA.AA.'],
  sit: [blank, ...horns, '...ACACCCCACA...', ...snout,
    '.AA.ABCDDCBA.AA.', '.ABAACDDDDCAABA.', '..AAAABBBBAAAA..'],
  sleep: [blank, blank, blank, ...horns, '...AAACCCCAAA...', ...snout, '..AABBBAABBBAA..'],
  dance: [...horns, 'A..ACACCCCACA..A', 'AA.ACBDDDDBCA.AA', 'ACAABDADDADBAACA',
    'ABCAAADBBDAAACBA', 'AABACBCDDCBCABAA', '..AAACDDDDCAAA..', '....ABBDDBBA....', '...AAA...AAA....'],
}

export const styles = ['short', 'bob', 'ponytail'] as const
export type HairStyle = typeof styles[number]
export const hairColors = ['dark', 'copper', 'silver'] as const
export type HairColor = typeof hairColors[number]
const hairPaint = {
  dark: ['#493350', '#81678c'], copper: ['#ad4732', '#ff9557'], silver: ['#9696bb', '#f3f5ff'],
}

export const outfits = ['shirt', 'coat', 'overalls'] as const
export type Outfit = typeof outfits[number]

const clothing = {
  shirt: {
    front: ['....ACCDDCCA....', '...ANBCCCCBNA...', '....ABBBBBBA....'],
    asleep: ['....ACCDDCCA....', '...ANNCCCCNNA...'],
    dancing: ['..ANACCDDCCANA..', '...AABCCCCBAA...', '....ABBBBBBA....'],
  },
  coat: {
    front: ['...ACBDFFDBCA...', '..ANBCBFFBCBNA..', '...ABCCGGCCBA...'],
    asleep: ['...ACBDFFDBCA...', '..ABNNBGGBNNBA..'],
    dancing: ['..ANABDFFDBANA..', '...ACCBFFBCCA...', '...ABCCGGCCBA...'],
  },
  overalls: {
    front: ['....ADCDDCDA....', '...ANDFCCFDNA...', '....ABCHHCBA....'],
    asleep: ['....ADCDDCDA....', '...ANNFCCFNNA...'],
    dancing: ['..ANADCDDCDANA..', '...AADFCCFDAA...', '....ABCHHCBA....'],
  },
}

function humanFrames(style: HairStyle, outfit: Outfit = 'shirt') {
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
  const { front, asleep, dancing } = clothing[outfit]
  return {
    stand: [...head, ...front, '.....AA..AA.....', '....AAA..AAA....'],
    sit: [blank, ...head, ...front, '...AAAA..AAAA...'],
    sleep: [blank, blank, ...top, '...ALAANNAALA...', sides[1], sides[2], ...asleep, '....AAAAAAAA....'],
    dance: [...head, ...dancing, '....AA...AAA....', '...AAA....AA....'],
  }
}

function catfolkFrames(style: HairStyle, outfit?: Outfit) {
  const poses = humanFrames(style, outfit)
  for (const [pose, rows] of Object.entries(poses)) {
    const y = rows.findIndex(row => row !== blank)
    rows[y] = '..AA.AAAAAA.AA..'
    rows[y + 1] = '..AEAMMLLLLAEA..'
    rows[y + 2] = '..ALMMLLLLLLLA..'
    if (style === 'ponytail') rows[y + 2] = '.ALLMMLLLLLLLA..'
    rows[y + 5] = '.AAD' + rows[y + 5].slice(4, 12) + 'DAA.'
    rows[y + 6] = '..AA' + rows[y + 6].slice(4, 12) + 'AA..'
    if (pose !== 'sleep') {
      rows[9] = rows[9].slice(0, 13) + '.AM'
      rows[10] = rows[10].slice(0, 12) + 'ALMA'
      rows[11] = rows[11].slice(0, 12) + 'AAA.'
    }
  }
  return poses
}

export const kinds = ['slime', 'robot', 'ghost', 'human', 'fox', 'dragon', 'catfolk'] as const
export type AvatarKind = typeof kinds[number]
export const frames = { slime, robot, ghost, human: humanFrames('short'), fox, dragon, catfolk: catfolkFrames('short') }
export function wearsOutfits(kind?: AvatarKind) {
  return kind === 'human' || kind === 'catfolk'
}
export function artwork(kind: AvatarKind, style: HairStyle = 'short', outfit?: Outfit) {
  if (kind === 'catfolk') return catfolkFrames(style, outfit)
  return kind === 'human' ? humanFrames(style, outfit) : frames[kind]
}
export function inks([shadow, light]: [string, string], hair: HairColor = 'dark'): Record<string, string> {
  return { P: '#ff386e', L: hairPaint[hair][0], M: hairPaint[hair][1], N: '#ffd0a5', F: '#ffe990', G: '#ffa532', H: '#fff6df', I: '#166843', J: '#94f971', K: '#9d2351', A: '#251939', B: shadow, C: light, D: '#fffde3', E: '#ff869d' }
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

const eyeRows = {
  slime: { stand: 5, sit: 7, sleep: 7, dance: 5 },
  robot: { stand: 5, sit: 6, sleep: 7, dance: 5 },
  ghost: { stand: 5, sit: 7, sleep: 8, dance: 5 },
  human: { stand: 4, sit: 5, sleep: 6, dance: 4 },
  catfolk: { stand: 4, sit: 5, sleep: 6, dance: 4 },
  fox: { stand: 4, sit: 5, sleep: 7, dance: 4 },
  dragon: { stand: 4, sit: 5, sleep: 7, dance: 4 },
} satisfies Record<AvatarKind, Record<keyof typeof slime, number>>

export function expression(reaction?: string) {
  switch (reaction) {
    case 'laugh':
    case 'clap':
    case 'like': return 'smile'
    case 'heart': return 'heart'
    case 'surprise': return 'surprise'
    case 'wave': return 'wink'
  }
}

// Each eye is three pixels wide. Keep the original colors between the eyes.
export function avatarFrame(kind: AvatarKind, pose: keyof typeof slime, hat: Hat,
  style?: HairStyle, outfit?: Outfit, mood?: ReturnType<typeof expression>) {
  const rows = artwork(kind, style, outfit)[pose]
  if (!mood) return dressed(rows, hat)
  const result = rows.slice()
  const y = eyeRows[kind][pose]
  const bg = wearsOutfits(kind) ? 'N' : kind === 'robot' ? 'A' : 'C'
  const pupil = kind === 'robot' ? 'D' : 'A'
  const draw = (offset: number, left: string, right = left) => {
    const line = result[y + offset]
    result[y + offset] = line.slice(0, 4) + left + line.slice(7, 9) + right + line.slice(12)
  }
  if (mood === 'heart') {
    draw(-1, 'P' + bg + 'P')
    draw(0, 'PPP')
    draw(1, bg + 'P' + bg)
  } else if (mood === 'surprise') {
    draw(-1, bg + 'D' + bg)
    draw(0, 'DAD')
    draw(1, bg + 'D' + bg)
  } else {
    const open = bg + pupil + bg
    const offset = kind === 'fox' ? -1 : 0
    draw(offset, open)
    draw(offset + 1, pupil + bg + pupil, mood === 'wink' ? open : pupil + bg + pupil)
  }
  return dressed(result, hat)
}
