import Phaser from 'phaser'

class Office extends Phaser.Scene {
  preload() {
    this.load.image('tiles', '/office/office.png')
    this.load.tilemapTiledJSON('room', '/office/office.tmj')
  }

  create() {
    const map = this.make.tilemap({ key: 'room' })
    const tiles = map.addTilesetImage('office', 'tiles')!
    map.createLayer('Floor', tiles)
    map.createLayer('Furniture', tiles)
  }
}

export function mountOffice(parent: HTMLElement) {
  return new Phaser.Game({
    type: Phaser.CANVAS, parent, width: 352, height: 192,
    pixelArt: true, audio: { noAudio: true }, banner: false,
    scene: Office,
  })
}
