import sharp from 'sharp'
import toIco from 'to-ico'
import { readFileSync, writeFileSync } from 'fs'
import { resolve, dirname } from 'path'
import { fileURLToPath } from 'url'

const __dirname = dirname(fileURLToPath(import.meta.url))
const svgPath = resolve(__dirname, 'appicon.svg')

// PNG 1024x1024
const pngBuf = await sharp(svgPath).resize(1024, 1024).png().toBuffer()
writeFileSync(resolve(__dirname, 'appicon.png'), pngBuf)
console.log('appicon.png written')

// ICO (256, 48, 32, 16)
const sizes = [256, 48, 32, 16]
const pngs = await Promise.all(
  sizes.map(s => sharp(svgPath).resize(s, s).png().toBuffer())
)
const icoBuf = await toIco(pngs)
writeFileSync(resolve(__dirname, 'windows/icon.ico'), icoBuf)
console.log('windows/icon.ico written')
