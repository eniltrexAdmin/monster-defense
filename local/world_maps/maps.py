"""The maps, as letters. This is the only file to change to edit a map or to add a world.

Each letter is a tile of 32 pixels, and a map is 15 x 25. After a change run generate.py.
"""
from dataclasses import dataclass, field


@dataclass(frozen=True)
class Terrain:
    climate: str = None  # which tileset. None: the one of the scene, or else of the cells beside it
    patch: bool = False  # the other colour of ground (dark grass, ice, oasis)
    # How likely is each thing to grow in the cell, from 0 to 1. What's left is empty ground.
    mountain: float = 0
    hill: float = 0
    tree: float = 0


LEGEND = {
    "~": Terrain("grass"),  # sea
    "r": Terrain("grass"),  # river
    "+": Terrain(),  # path
    "B": Terrain(),  # bridge: a path over the river

    # World map: each letter says its climate
    "m": Terrain("grass", mountain=0.66, hill=0.12, tree=0.14),
    ".": Terrain("grass", hill=0.03, tree=0.4),
    "f": Terrain("grass", patch=True, tree=0.85),
    "s": Terrain("snow", mountain=0.62, hill=0.1, tree=0.16),
    "i": Terrain("snow", patch=True, mountain=0.05, tree=0.35),
    "d": Terrain("desert", mountain=0.16, hill=0.1, tree=0.16),
    "o": Terrain("desert", patch=True, tree=0.7),

    # Levels of a world: the climate is the one of the scene
    "_": Terrain(),  # empty
    "M": Terrain(mountain=0.75, hill=0.12, tree=0.1),
    "R": Terrain(mountain=0.3, hill=0.25, tree=0.2),
    "T": Terrain(hill=0.05, tree=0.6),
    "F": Terrain(patch=True, tree=0.85),
}

# name: tileset, column, row of its foot, tiles tall (one more than it looks, for the flag).
BUILDINGS = {
    "cave_tower": ("grass", 28, 57, 3), "cave": ("grass", 16, 54, 2), "cave_mine": ("grass", 4, 62, 2),
    "ice_castle": ("snow", 20, 62, 3), "ice_village": ("snow", 8, 50, 2), "ice_tower": ("snow", 6, 54, 2),
    "forest_castle": ("grass", 21, 62, 3), "forest_village": ("grass", 9, 50, 2),
    "forest_mill": ("grass", 9, 58, 2), "farm": ("grass", 12, 50, 2),
    "desert_castle": ("desert", 28, 60, 3), "desert_village": ("desert", 10, 50, 2),
    "desert_pool": ("desert", 13, 52, 2), "desert_tower": ("desert", 10, 54, 2),
}


@dataclass(frozen=True)
class Scene:
    ground: str
    buildings: list  # (name, column, row of the foot)
    seed: int  # another number gives other mountains and trees
    climate: str = None  # None when the letters say it
    beach: bool = False  # the sea ends in sand instead of a cliff
    sea_rocks: list = field(default_factory=list)  # (column, row)
    ship: tuple = None  # pixels


# The river is between the worlds, so the tap areas are exactly the four quarters of the screen.
WORLD_MAP = Scene(
    seed=7,
    ship=(53, 84),
    sea_rocks=[(3, 1), (1, 6)],
    ground="""
~~~~~~mmsssssss
~~~~~~mmsssssss
~~~~~mmmssiisss
~~~~~mmmsiiiiss
~~~~mmmmssiisss
~~~~mmmssssssss
~~~mmmmmsssssss
~~~mm++++++++ss
~~~mm+mmssss+ss
mrmmm+mmssss+ss
mrmmm+mssiis+ss
mrrmm+mmsiis+ss
..rrrBrrdddd+dd
.ff..+.rdddd+dd
ffff.+.rddoo+dd
ffff.+.rdooo+dd
fff..+.rddoo+dd
.ff..+.rdddd+dd
..+++++B+++++dd
..+....rddddddd
..+.ff.rddddddd
..+ffffrddooddd
.ffffffrdoooodd
ffffff.rddooddd
.ffff..rddddddd
""",
    buildings=[
        ("cave_tower", 5, 6), ("cave", 3, 10), ("cave", 6, 9), ("cave_mine", 4, 8),
        ("ice_castle", 12, 6), ("ice_village", 10, 8), ("ice_tower", 9, 11), ("ice_village", 13, 9),
        ("forest_castle", 2, 17), ("forest_village", 4, 19), ("forest_mill", 1, 19), ("farm", 3, 19),
        ("forest_village", 6, 16), ("farm", 6, 15),
        ("desert_castle", 11, 17), ("desert_village", 9, 19), ("desert_pool", 10, 21), ("desert_tower", 13, 20),
    ],
)

# The level buttons cover columns 5 to 9, so the middle is empty and the scenery is on the sides.
LEVELS = {
    1: Scene(climate="grass", seed=3, ground="""
MMMMMMMMMMMMMMM
MMMM_______MMMM
MMM________MMMM
MM_________MMMM
MM_++++++++++MM
MMMM_______M+MM
MMMM_______M+MM
MMM________M+MM
MM+++++++++++MM
MM+M_______MMMM
MM+M_______MMMM
MM+M_______MMMM
~~+++++++++++MM
~~~~_______M+MM
~~~~_______M+MM
~~~~_______M+MM
~~+++++++++++MM
MM+M_______MMMM
MM+M_______MMMM
MM+M_______MMMM
MM++++++___MMMM
MMMM___+___MMMM
MMMT___+___TMMM
_______+_______
_______+_______
""", buildings=[("cave_tower", 2, 4), ("cave", 11, 10), ("cave_mine", 13, 11), ("cave", 3, 6),
                ("cave", 12, 18), ("cave_mine", 0, 18), ("cave", 3, 21)]),

    2: Scene(climate="snow", seed=5, ground="""
MMMMMMMMMMMMMMM
MMMM_______MMMM
MMM________MMMM
MM_________MMMM
MM_++++++++++MM
FFMM_______F+MM
FFFM_______F+FM
FFM________M+FM
MM+++++++++++MM
MM+M_______~~~~
MM+F_______~~~~
MF+F_______~~~~
MF+++++++++++MM
MMMM_______M+MM
MMFF_______M+FF
MFFF_______M+FF
MM+++++++++++MM
MM+M_______MMMM
MM+M_______FFMM
MM+M_______FFFM
MM++++++___FFMM
MMMM___+___MMMM
MMMT___+___TMMM
_______+_______
_______+_______
""", buildings=[("ice_castle", 2, 4), ("ice_village", 13, 6), ("ice_village", 2, 14), ("ice_tower", 1, 6),
                ("ice_tower", 12, 18), ("ice_village", 3, 18)]),

    3: Scene(climate="grass", seed=11, beach=True, ground="""
FFFFFFFFFFFFFFF
FFFT_______TFFF
TTT________TFFF
TT_________TTFF
TT_++++++++++TT
TTTT_______T+TT
FFFT_______T+TT
FFFF_______T+TF
TT+++++++++++TF
TT+T_______TTFF
TT+T_______FFFF
FT+T_______TFFF
TT+++++++++++TT
TTTT_______T+TT
rrrrrrrrrrrrBrr
TTFF_______T+TT
TT+++++++++++TT
TT+T_______~~~~
FT+T_______~~~~
TT+T_______~~~~
TT++++++___TTTT
FFFT___+___TFFF
TTTT___+___TTTT
_______+_______
_______+_______
""", buildings=[("forest_castle", 2, 4), ("forest_village", 13, 6), ("farm", 11, 6), ("forest_mill", 12, 9),
                ("forest_village", 11, 9), ("farm", 1, 13), ("forest_village", 2, 13), ("forest_mill", 0, 18),
                ("farm", 3, 18)]),

    4: Scene(climate="desert", seed=4, beach=True, ground="""
RRRRRRRRRRRRRRR
RRRR_______RRRR
RRR________RRRR
RR_________RRRR
RR_++++++++++RR
RRRR_______R+RR
~~~~_______R+RR
~~~~_______R+RR
RR+++++++++++RR
RR+R_______RRRR
RR+R_______FFRR
RR+R_______FFFR
RR+++++++++++RR
RRRR_______R+RR
RFFR_______R+RR
FFFR_______R+RR
RR+++++++++++RR
RR+R_______RRRR
RR+R_______RRRR
RR+R_______RRRR
RR++++++___RFFR
RRRR___+___FFFF
RRRR___+___RRRR
_______+_______
_______+_______
""", buildings=[("desert_castle", 2, 4), ("desert_village", 13, 6), ("desert_pool", 12, 10),
                ("desert_village", 3, 14), ("desert_tower", 12, 18), ("desert_village", 0, 18),
                ("desert_tower", 3, 10)]),
}
