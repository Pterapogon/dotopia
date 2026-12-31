import Phaser from 'phaser'
import { colors, palette, connectOffice, type Player, type Snapshot, type SendVoice } from './presence'
import { step } from './movement'

type Report = (state: Snapshot | null, listen: SendVoice) => void

class Office extends Phaser.Scene {
  constructor(private report: Report, private roomId: number, private guest: boolean) {
    super('office')
  }

  preload() {
    this.load.image('tiles', '/office/office.png')
    this.load.tilemapTiledJSON('room', '/office/office.tmj')
  }

  create() {
    const map = this.make.tilemap({ key: 'room' })
    const tiles = map.addTilesetImage('office', 'tiles')!
    map.createLayer('Floor', tiles)
    const furniture = map.createLayer('Furniture', tiles)!
    const room = {
      width: map.width, height: map.height,
      hasTileAt: (x: number, y: number) => furniture.hasTileAt(x, y),
    }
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
    const frames = {
      stand: standing,
      sit: ['................', '................', ...standing.slice(0, 7),
        'AACEECCAACCEECAA', 'ABBBBBBBBBBBBBBA', '.AAAAAAAAAAAAAA.'],
      sleep: ['................', '................', '................', '................',
        '....AAAAAAAA....', '..AACDDCCCCCAA..', '.ACDDCCCCCCCCCA.', 'ACCCAACCCCAACCCA',
        'ACCEECCCCCCEECCA', 'ABCCCCCAACCCCCBA', '.ABBBBBBBBBBBBA.', '..AAAAAAAAAAAA..'],
      dance: [...standing.slice(0, 5), 'AACCACCCCCCAACAA', 'ACCAACCCCCCAACCA',
        'AAEECCCAACCCEEAA', '.ACCCCAAAACCCCA.', ...standing.slice(9)],
    }
    for (const color of colors) {
      for (const [pose, data] of Object.entries(frames)) {
        this.textures.generate(color + '-' + pose, {
          pixelWidth: 1, data,
          palette: { ...Phaser.Create.Palettes.ARNE16, A: '#251939', B: palette[color][0], C: palette[color][1], D: '#fffde3', E: '#ff869d' },
        })
      }
    }
    const petSprites = {
      cat: ['.A.....A.', '.AA...AA.', '.ABAAABA.', 'ABBBBBBBA', 'ABABBBABA', 'ABBCCCBBA', '.ABBBBBA.', '.AA...AA.'],
      bunny: ['..A...A..', '.ACA.ACA.', '.ACA.ACA.', '.ACAAACA.', 'ACCCCCCCA', 'ACACCCACA', 'ACCCBCCCA', '.ACCCCCA.', '.AA...AA.'],
    }
    for (const [name, data] of Object.entries(petSprites)) {
      this.textures.generate(name, {
        pixelWidth: 1, data, palette: { ...Phaser.Create.Palettes.ARNE16, A: '#291936', B: '#ffab42', C: '#fff1db' },
      })
    }
    const companions = new Map<number, Phaser.GameObjects.Image>()
    const avatars = new Map<number, Phaser.GameObjects.Container>()
    let self: Player | undefined
    const connection = connectOffice(state => {
      const players = state?.players ?? []
      self = players.find(player => player.id === state?.self)
      this.report(state, connection.listen)
      const active = new Set(players.map(p => p.id))
      for (const [id, avatar] of avatars) {
        if (!active.has(id)) {
          this.tweens.killTweensOf(avatar)
          this.tweens.killTweensOf(avatar.getByName('slime'))
          const pet = companions.get(id)
          if (pet) {
            this.tweens.killTweensOf(pet)
            pet.destroy()
            companions.delete(id)
          }
          avatar.destroy()
          avatars.delete(id)
        }
      }
      for (const player of players) {
        const { id } = player
        const x = player.x * 16 + 8
        const y = player.y * 16 + 8
        const texture = (player.avatarColor ?? 'mint') + '-' + (player.pose ?? 'stand')
        let avatar = avatars.get(id)
        if (!avatar) {
          const mine = id === state?.self
          const slime = this.add.image(0, 0, texture).setName('slime')
          avatar = this.add.container(x, y, [
            this.add.ellipse(0, 5, 16, 5, 0x261737, 0.45), slime,
          ])
          if (mine) {
            avatar.setDepth(1)
            avatar.add(this.add.triangle(0, -11, 0, 0, 8, 0, 4, 4, 0xfff7ae).setStrokeStyle(1, 0x39244a))
          } else {
            avatar.add(this.add.text(0, -14, '#' + id, {
              fontFamily: 'monospace', fontSize: '8px', backgroundColor: '#30254b',
            }).setOrigin(0.5))
          }
          avatars.set(id, avatar)
        } else if (avatar.getData('x') !== x || avatar.getData('y') !== y) {
          this.tweens.killTweensOf(avatar)
          this.tweens.add({ targets: avatar, x, y, duration: 120 })
        }
        const sprite = avatar.getByName('slime') as Phaser.GameObjects.Image
        if (sprite.texture.key !== texture) sprite.setTexture(texture)
        if (avatar.getData('pose') !== player.pose) {
          this.tweens.killTweensOf(sprite)
          sprite.setPosition(0, 0).setAngle(0)
          if (player.pose === 'dance' && !window.matchMedia('(prefers-reduced-motion: reduce)').matches) {
            this.tweens.add({ targets: sprite, y: -3, duration: 210, ease: 'Sine.Out', yoyo: true, repeat: -1 })
            this.tweens.add({ targets: sprite, angle: { from: -12, to: 12 }, duration: 420, yoyo: true, repeat: -1 })
          }
        }
        const pet = companions.get(id)
        if (pet && !player.pet) {
          this.tweens.killTweensOf(pet)
          pet.destroy()
          companions.delete(id)
        } else if (player.pet) {
          if (!pet) {
            companions.set(id, this.add.image(x - 9, y + 4, player.pet).setDepth(2))
          } else {
            if (pet.texture.key !== player.pet) pet.setTexture(player.pet)
            if (avatar.getData('x') !== x || avatar.getData('y') !== y) {
              this.tweens.killTweensOf(pet)
              const side = x < avatar.getData('x') ? 9 : -9
              this.tweens.add({ targets: pet, x: x + side, y: y + 4, duration: 180, ease: 'Sine.Out' })
            }
          }
        }
        avatar.setData({ x, y, pose: player.pose })
      }
    }, this.roomId, this.guest)
    this.events.once(Phaser.Scenes.Events.SHUTDOWN, connection.stop)
    this.events.once(Phaser.Scenes.Events.DESTROY, connection.stop)
    const keys = this.input.keyboard!.createCursorKeys()
    this.input.keyboard!.removeCapture(['LEFT', 'RIGHT', 'UP', 'DOWN'])
    const controls = [
      [keys.left, 'ArrowLeft'], [keys.right, 'ArrowRight'],
      [keys.up, 'ArrowUp'], [keys.down, 'ArrowDown'],
    ] as const
    // Preserve taps that start and end between animation frames.
    let pending: typeof controls[number] | undefined
    for (const control of controls) {
      control[0].on('down', () => { if (self) pending = control })
    }
    let nextMove = 0
    this.events.on(Phaser.Scenes.Events.UPDATE, (time: number) => {
      if (document.querySelector('dialog[open]')) { pending = undefined; return }
      if (!self || time < nextMove) return
      const input = pending ?? controls.find(([key]) => key.isDown)
      pending = undefined
      if (!input) return
      if (step(self, input[1], room) === self) return
      nextMove = time + 140
      connection.move(input[1])
    })
  }
}

export function mountOffice(parent: HTMLElement, report: Report, roomId = 0, guest = false) {
  return new Phaser.Game({
    type: Phaser.CANVAS, parent, width: 352, height: 192,
    pixelArt: true, audio: { noAudio: true }, banner: false,
    scene: new Office(report, roomId, guest),
  })
}
