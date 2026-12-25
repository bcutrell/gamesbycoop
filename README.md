# Games by Coop

Games made by a kid, with [Claude Code](https://claude.ai/code) + Dad for debugging.

**Play them here: https://bcutrell.github.io/gamesbycoop/**

![The home page, with a card for each game](pictures/home.png)

## Games

| Game | What you do | Controls |
| --- | --- | --- |
| [Don't Fall Ball](https://bcutrell.github.io/gamesbycoop/dontfallball/) | Place shapes to keep the ball out of the hole for 10 seconds | Mouse |
| [Jump on Blocks](https://bcutrell.github.io/gamesbycoop/jumponblocks/) | Jump on the falling blocks and stay off the spikes | Keyboard |
| [Block Builder](https://bcutrell.github.io/gamesbycoop/blockbuilder/) | Stack blocks to build houses, castles and a stadium | Mouse or touch |

Scores, money and buildings are saved in your own browser.

### Jump on Blocks

![Jump on Blocks gameplay](jumponblocks/gameplay.gif)

Move with the arrow keys or A/D. Jump with space, up or W. Every point earns
10 cents to spend on new characters.

Pick a difficulty from the button under PLAY. Harder ones score faster and drop
blocks faster, but give you a wider screen to run around in:

| Difficulty | Points per second |
| --- | --- |
| Easy | 1 |
| Normal | 2 |
| Hard | 5 |
| Insane | 10 |
| Extreme | 20 |

This game was first written in Go. That version is still in the git history.

## Run it on your own computer

Download the repo and open `index.html` in a browser. There is nothing to
install or build. Don't Fall Ball needs the internet for its physics library.

## Add a game

1. Make a folder with the game's `index.html` in it.
2. Add an "All games" link back to `../index.html`.
3. Save a picture of it in `pictures/`, with the same name as the folder.
4. Add a line to `GAMES` in the main `index.html`.
