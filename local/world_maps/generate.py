#!/usr/bin/env python3
"""Draws the pictures of the world and level selection screens out of the tilesets.

    python3 local/world_maps/generate.py

The maps are in maps.py. The tilesets aren't in git: they have to be in the tilesets folder.
It writes sprite sheets in ebiten/assets, with the frames side by side, each as big as the screen:
  - world_selection/world_map.png: the map of the worlds.
  - world_selection/world_fog.png: fog over the four worlds. The game draws only the locked quarters.
  - level_selection/world_N.png: the background of the levels of each world.
The frames animate the sea, so a picture without sea has only one.

How a picture is made, from bottom to top: ground, darker patches, path, river, bridges, sea,
and then mountains, trees and buildings, starting with the ones at the back (see Painter.frames).
Needs Pillow (pip install pillow).
"""
import random
from pathlib import Path

from PIL import Image, ImageFilter

from maps import BUILDINGS, LEGEND, LEVELS, WORLD_MAP

TILE = 32
HALF = TILE // 2
COLS, ROWS = 15, 25
SCREEN = (450, 800)
CROP_X = (COLS * TILE - SCREEN[0]) // 2  # the map is a bit wider than the screen
SEA_FRAMES = 6
FOG_FRAMES = 4
FOG_SHADE = 90  # 0-255: how much the fog darkens the world below

HERE = Path(__file__).resolve().parent
TILESETS = HERE / "tilesets"
ASSETS = HERE.parent.parent / "ebiten" / "assets"

# The ship isn't in the tilesets: each letter is a pixel.
SHIP = """
.......k........
.......kk.......
......wkwk......
.....wwkwwk.....
....wwwkwwwk....
...wwwwkwwwwk...
..wwwwwkwwwwk...
..kkkkkkkkkkk...
.......k........
kkkkkkkkkkkkkkk.
kbbbbbbbbbbbbk..
.kbBbBbBbBbBk...
..kBBBBBBBBk....
...kkkkkkkk.....
""".split()
SHIP_COLORS = {"k": (62, 39, 49, 255), "w": (224, 227, 234, 255), "b": (192, 110, 91, 255), "B": (133, 80, 80, 255)}


def load(name):
    return Image.open(TILESETS / name).convert("RGBA")


SHEETS = {climate: load(climate + ".png") for climate in ("grass", "snow", "desert")}
FOG_SHEET = load("fog.png")


class Blob:
    """Where the tiles of a shape with borders (sea, path, forest...) are in a sheet.

    corner is the top left tile of its 3x3 square. inner gives, for each quarter of a tile
    (left/right, top/bottom), the tile to use when only the diagonal neighbour is missing.
    """

    def __init__(self, corner, inner_block=None, inner_tile=None):
        self.x, self.y = corner
        self.inner_block, self.inner_tile = inner_block, inner_tile

    def quarter(self, right, bottom, horizontal, vertical, diagonal):
        if horizontal and vertical and not diagonal:
            if self.inner_tile:
                return self.inner_tile
            # a 2x2 block with the hole in the middle: the quarter touching it is in the opposite tile
            x, y = self.inner_block
            return x + (not right), y + (not bottom)
        column = 1 if horizontal else 2 * right
        row = 1 if vertical else 2 * bottom
        return self.x + column, self.y + row


PATH = Blob((1, 3), inner_tile=(2, 4))
RIVER = Blob((5, 3), inner_tile=(6, 4))
PATCH = Blob((12, 3), inner_block=(12, 6))  # also the ragged border between climates
CLIFF_SEA = Blob((4, 8), inner_block=(4, 11))
BEACH_SEA = Blob((4, 13), inner_block=(4, 16))
DEEP_SEA = Blob((4, 28), inner_block=(4, 31))
FOG = Blob((4, 0), inner_block=(4, 3))


def tile(sheet, x, y, height=1):
    return sheet.crop((x * TILE, (y - height + 1) * TILE, (x + 1) * TILE, (y + 1) * TILE))


def paste_clipped(image, sprite, x, y):
    """Like alpha_composite, but the sprite can stick out of the image."""
    layer = Image.new("RGBA", image.size)
    layer.paste(sprite, (x, y))
    image.alpha_composite(layer)


def draw_blob(image, sheet_at, blob, cells, shift=0):
    """Draws the cells choosing the border of each quarter of tile from the neighbours."""
    for cx, cy in cells:
        for right in (0, 1):
            for bottom in (0, 1):
                dx, dy = 2 * right - 1, 2 * bottom - 1
                left, top = cx * TILE + right * HALF, cy * TILE + bottom * HALF
                if not (0 <= left < image.width and 0 <= top < image.height):
                    continue
                tx, ty = blob.quarter(
                    right, bottom,
                    (cx + dx, cy) in cells, (cx, cy + dy) in cells, (cx + dx, cy + dy) in cells)
                x, y = (tx + shift) * TILE + right * HALF, ty * TILE + bottom * HALF
                image.alpha_composite(sheet_at(cx, cy).crop((x, y, x + HALF, y + HALF)), (left, top))


class Painter:
    """Draws one scene of maps.py."""

    def __init__(self, scene):
        self.scene = scene
        self.rows = scene.ground.split()
        assert len(self.rows) == ROWS and all(len(row) == COLS for row in self.rows), "a map is 15 x 25"
        self.water = SHEETS[scene.climate or "grass"]

    def frames(self):
        ground, scenery = self.ground(), self.scenery()
        frames = []
        for number in range(SEA_FRAMES if self.cells("~") else 1):
            image = ground.copy()
            self.draw_sea(image, number)
            for sprite, x, y in scenery:
                paste_clipped(image, sprite, x * TILE, (y + 1) * TILE - sprite.height)
            frames.append(image.crop((CROP_X, 0, CROP_X + SCREEN[0], SCREEN[1])))
        return frames

    # Reading the map

    def at(self, x, y):
        """The letter of a cell. Outside of the map it goes on like the closest cell."""
        return self.rows[min(max(y, 0), ROWS - 1)][min(max(x, 0), COLS - 1)]

    def cells(self, letters):
        # One more cell around the map, so nothing has a border at the edge of the screen.
        return {(x, y) for y in range(-1, ROWS + 1) for x in range(-1, COLS + 1) if self.at(x, y) in letters}

    def climate(self, x, y):
        """A path doesn't say its climate, so it's taken from the closest cell at its side."""
        if self.scene.climate:
            return self.scene.climate
        for distance in range(COLS):
            for dx in (distance, -distance):
                climate = LEGEND[self.at(x + dx, y)].climate
                if climate:
                    return climate
        return "grass"

    def sheet_at(self, x, y):
        return SHEETS[self.climate(x, y)]

    def river_mouths(self):
        return {(x, y) for x, y in self.cells("~") if self.at(x, y + 1) == "r"}

    # Drawing it

    def new_image(self):
        return Image.new("RGBA", (COLS * TILE, ROWS * TILE))

    def ground(self):
        image = self.new_image()
        climates = {(x, y): self.climate(x, y) for y in range(-1, ROWS + 1) for x in range(-1, COLS + 1)}
        self.fill(image, self.scene.climate or "grass")
        if not self.scene.climate:
            for climate in ("desert", "snow"):
                cells = {cell for cell in climates if climates[cell] == climate}
                if climate == "desert":  # goes on below the snow, to have no grass in between
                    cells |= {(x, y - 1) for x, y in cells if climates.get((x, y - 1)) == "snow"}
                self.fill(image, climate, cells)

        patches = self.cells([letter for letter in LEGEND if LEGEND[letter].patch])
        for climate, sheet in SHEETS.items():
            draw_blob(image, lambda x, y: sheet, PATCH, {c for c in patches if climates[c] == climate})

        draw_blob(image, self.sheet_at, PATH, self.cells("+B"))
        draw_blob(image, lambda x, y: self.water, RIVER, self.cells("rB") | self.river_mouths())
        for x, y in self.cells("B"):
            path_goes_down = self.at(x, y - 1) in "+B"
            image.alpha_composite(tile(self.water, 11, 2 if path_goes_down else 1), (x * TILE, y * TILE))
        return image

    def fill(self, image, climate, cells=None):
        """Covers the image, or only some cells with a ragged border, with the ground of a climate."""
        ground = self.new_image()
        for y in range(ROWS):
            for x in range(COLS):
                ground.paste(tile(SHEETS[climate], 0, 0), (x * TILE, y * TILE))
        if cells is None:
            image.paste(ground)
            return
        shape = self.new_image()
        draw_blob(shape, lambda x, y: SHEETS["grass"], PATCH, cells)
        image.paste(ground, (0, 0), shape.getchannel("A"))

    def draw_sea(self, image, frame):
        sea = self.cells("~")
        around = [(dx, dy) for dx in (-1, 0, 1) for dy in (-1, 0, 1)]
        deep = {(x, y) for x, y in sea if all(self.at(x + dx, y + dy) == "~" for dx, dy in around)}
        # In the tileset each frame of the sea is 7 tiles to the right of the previous one (3 the mouths).
        layer = self.new_image()
        draw_blob(layer, lambda x, y: self.water, BEACH_SEA if self.scene.beach else CLIFF_SEA, sea, frame * 7)
        draw_blob(layer, lambda x, y: self.water, DEEP_SEA, deep, frame * 7)
        for x, y in self.river_mouths():
            layer.paste(tile(self.water, 1 + frame * 3, 25), (x * TILE, y * TILE))
        image.alpha_composite(layer)
        for x, y in self.scene.sea_rocks:
            image.alpha_composite(tile(self.water, 12, 1), (x * TILE, y * TILE))
        if self.scene.ship:
            x, y = self.scene.ship
            paste_clipped(image, draw_ship(), x, y + (2 if frame >= SEA_FRAMES // 2 else 0))

    def scenery(self):
        """Buildings, and random mountains and trees: (image, column, row of the foot), the back ones first."""
        rng = random.Random(self.scene.seed)
        items = []
        taken = self.cells("~r+B")
        for name, x, y in self.scene.buildings:
            climate, tx, ty, height = BUILDINGS[name]
            items.append((tile(SHEETS[climate], tx, ty, height), x, y))
            taken |= {(x, y - h) for h in range(max(1, height - 1))}
            taken.add((x, y + 1))  # a mountain below would cover it

        for y in range(ROWS):
            for x in range(COLS):
                if (x, y) in taken:
                    continue
                terrain = LEGEND[self.at(x, y)]
                mountain, hill = terrain.mountain, terrain.hill
                if (x, y - 1) in taken and self.at(x, y - 1) not in "~r":
                    hill, mountain = hill + mountain, 0  # the peak would cover what's above
                sheet, dice = self.sheet_at(x, y), rng.random()
                if dice < mountain:
                    items.append((tile(sheet, 4, 1, 2), x, y))
                elif dice < mountain + hill:
                    items.append((tile(sheet, 3, 1), x, y))
                elif dice < mountain + hill + terrain.tree:
                    items.append((tile(sheet, rng.randrange(3), 1), x, y))
        return sorted(items, key=lambda item: item[2])


def draw_ship():
    ship = Image.new("RGBA", (16, len(SHIP)))
    for y, line in enumerate(SHIP):
        for x, char in enumerate(line):
            if char in SHIP_COLORS:
                ship.putpixel((x, y), SHIP_COLORS[char])
    return ship.resize((ship.width * 2, ship.height * 2), Image.NEAREST)


def draw_fog():
    """Each quarter has its own fog, with its border on the sides that touch other worlds."""
    width, height = SCREEN[0] // 2, SCREEN[1] // 2
    columns, rows = width // TILE + 2, height // TILE + 2
    frames = []
    for frame in range(FOG_FRAMES):
        image = Image.new("RGBA", SCREEN)
        for right in (0, 1):
            for bottom in (0, 1):
                # The fog is bigger than the quarter: its borders are seen only between worlds.
                cells = {(x, y) for x in range(columns) for y in range(rows)}
                fog = Image.new("RGBA", (columns * TILE, rows * TILE))
                draw_blob(fog, lambda x, y: FOG_SHEET, FOG, cells, frame * 7)
                shade = Image.new("RGBA", fog.size, (38, 43, 68, 0))
                shade.putalpha(solid(fog).point(lambda a: FOG_SHADE if a else 0))
                shade.alpha_composite(fog)
                left = 0 if right else width - fog.width
                top = 0 if bottom else height - fog.height
                quarter = Image.new("RGBA", (width, height))
                quarter.paste(shade, (left, top))
                image.paste(quarter, (right * width, bottom * height))
        frames.append(image)
    return frames


def solid(fog):
    """The fog tiles are stripes: this fills the gaps between them."""
    return fog.getchannel("A").filter(ImageFilter.MaxFilter(9)).filter(ImageFilter.MinFilter(9))


def save_sheet(frames, name):
    path = ASSETS / name
    path.parent.mkdir(exist_ok=True)
    sheet = Image.new("RGBA", (SCREEN[0] * len(frames), SCREEN[1]))
    for i, frame in enumerate(frames):
        sheet.paste(frame, (i * SCREEN[0], 0))
    sheet.save(path, optimize=True)
    print(path, sheet.size, path.stat().st_size // 1024, "KB")


if __name__ == "__main__":
    save_sheet(Painter(WORLD_MAP).frames(), "world_selection/world_map.png")
    save_sheet(draw_fog(), "world_selection/world_fog.png")
    for number, scene in LEVELS.items():
        save_sheet(Painter(scene).frames(), f"level_selection/world_{number}.png")
