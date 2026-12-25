import Phaser from 'phaser'
import { spawn, step } from './movement'

class Office extends Phaser.Scene {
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
    this.textures.generate('slime', {
      pixelWidth: 1,
      palette: { ...Phaser.Create.Palettes.ARNE16, A: '#251939', B: '#47c5ac', C: '#74ffcd', D: '#fffde3', E: '#ff869d' },
      data: [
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
      ],
    })
    let cell = spawn
    const avatar = this.add.container(cell.x * 16 + 8, cell.y * 16 + 8, [
      this.add.ellipse(0, 5, 16, 5, 0x261737, 0.45),
      this.add.image(0, 0, 'slime'),
      this.add.triangle(0, -11, 0, 0, 8, 0, 4, 4, 0xfff7ae).setStrokeStyle(1, 0x39244a),
    ])
    const keys = this.input.keyboard!.createCursorKeys()
    const controls = [
      [keys.left, 'ArrowLeft'], [keys.right, 'ArrowRight'],
      [keys.up, 'ArrowUp'], [keys.down, 'ArrowDown'],
    ] as const
    let moving = false
    this.events.on(Phaser.Scenes.Events.UPDATE, () => {
      if (moving) return
      const pressed = controls.filter(([key]) => Phaser.Input.Keyboard.JustDown(key))
      const input = pressed[0] ?? controls.find(([key]) => key.isDown)
      if (!input) return
      const next = step(cell, input[1], room)
      if (cell === next) return
      moving = true
      cell = next
      this.tweens.add({
        targets: avatar, x: cell.x * 16 + 8, y: cell.y * 16 + 8, duration: 140,
        onComplete: () => { moving = false },
      })
    })
  }
}

export function mountOffice(parent: HTMLElement) {
  return new Phaser.Game({
    type: Phaser.CANVAS, parent, width: 352, height: 192,
    pixelArt: true, audio: { noAudio: true }, banner: false,
    scene: Office,
  })
}
