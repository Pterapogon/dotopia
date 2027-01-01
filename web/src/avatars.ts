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

export const kinds = ['slime', 'robot', 'ghost'] as const
export type AvatarKind = typeof kinds[number]
export const frames = { slime, robot, ghost }
export function inks([shadow, light]: [string, string]): Record<string, string> {
  return { A: '#251939', B: shadow, C: light, D: '#fffde3', E: '#ff869d' }
}
