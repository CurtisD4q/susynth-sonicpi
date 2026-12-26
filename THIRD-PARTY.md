# What susynth-sonicpi is made from

A list of what is there and what its own pages say of it. It is not legal advice, and it does not
say what anyone may do. Sonic Pi's files were read at the commits `c5223008` (as it stood on
28 November 2026, when most of this came in) and `68a38d0` (read on 25 December 2026).

susynth-sonicpi as a whole is under the GNU General Public License, version 3.0 (`LICENSE`), by its
owner's choice of 25 December 2026. Until then its pages said Apache License 2.0; what was given out
before says so still. The parts below came from others or follow others' work, and are under the
licences named here. The texts are in `licenses/`, in `internal/rubyvm/LICENSES` and in `vendor/`.

**Where a part from Sonic Pi has no licence of its own**, it is kept under Sonic Pi's. That is the
owner's choice too, and Sonic Pi's author was not asked. It is for two things: the random numbers and
the `sc808_` drums. What Sonic Pi's page says of each is said beside it.

## In the program

| What | Where | Licence its source gives | Where it comes from |
| --- | --- | --- | --- |
| CRuby 4.0.0, compiled to WebAssembly | `internal/rubyvm/ruby.wasm.gz` | the Ruby licence or BSD-2-Clause; ruby.wasm's own tooling is MIT; other parts are in `ruby.wasm-NOTICE` | the npm package `@ruby/4.0-wasm-wasi` 2.10.1. The texts are in `internal/rubyvm/LICENSES` |
| 206 samples | `internal/synth/sonicpi_samples` | CC0 1.0 | Sonic Pi's `etc/samples`. The credits are in that folder's `README.md` |
| 5 streams of random numbers | `internal/rubyvm/randstream` | AGPL-3.0 or later, as Sonic Pi as a whole. Its page names none for these files by themselves, nor does the `README.md` beside them. The page as it stood on 28 November 2026 named no licence for the whole | the sound data, byte for byte, of Sonic Pi's `etc/buffers/rand-stream*.wav` |
| the chord table and the scale table | `CHORDS` and `SCALES` in `internal/rubyvm/runtime.rb` | a short permission by Sam Aaron, at the head of each file: see "The permission" below | Sonic Pi's `chord.rb` and `scale.rb`, which say they were ported from Overtone's `pitch.clj` |
| the way random numbers are read from the streams | `SPRng` in `internal/rubyvm/runtime.rb` | MIT, as Sonic Pi's page then said of its `app/` | written again after Sonic Pi's `SPRand` |
| `spread`, which places a number of hits evenly in a bar | `internal/rubyvm/runtime.rb` | MIT, as Sonic Pi's page then said of its `app/` | written again after `spread` in Sonic Pi's `lang/core.rb`, step for step |
| 48 synth voices | `internal/synth/native.go`, `native2.go`, `drums.go`, `pianodata.go`, `pianonoise.go` | by each design's file: see "The synths" | ported from Sonic Pi's designs; no file of Sonic Pi's is here |
| 38 effects | `internal/synth/fx*.go` | by each design's file: see "The effects" | ported from Sonic Pi's designs; no file of Sonic Pi's is here |
| filters and other units the voices and effects share | the same files | GPL-3.0 for SuperCollider as a whole; the notice in its `FilterUGens.cpp` says version 2 or later | they follow SuperCollider's formulas, as the comments here say |

The Go modules compiled in are kept in `vendor/`, each with its licence file:

| Licence | Modules |
| --- | --- |
| Apache-2.0 | `ebitengine/oto` (with Google's Oboe inside, also Apache-2.0), `ebitengine/purego`, `hajimehoshi/go-mp3`, `tetratelabs/wazero`, and `CurtisD4q/min-base`, `min-contracts`, `min-kit`, `min-media`, `min-sys`, `min-tools` |
| MIT | `jfreymuth/oggvorbis`, `jfreymuth/pulse` |
| BSD-3-Clause | `golang.org/x/sys`, and Go's standard library and runtime |

## The synths

The design each voice was ported from, under Sonic Pi's `etc/synthdefs/designs/`.

| Voices | Design | Licence |
| --- | --- | --- |
| `winwood_lead`, `bass_foundation`, `bass_highend` | `supercollider/`, a file for each | GPL-3.0. Each file says it was published under GPL v3 in SuperCollider's `stealthissound.scd` |
| `organ_tonewheel` | `supercollider/organ_tonewheel.scd` | GPL-3.0. The file names two sources, one of which was also released under MIT |
| the 16 `sc808_` drums | `supercollider/sc808.scd` | MIT, as Sonic Pi's page says of its designs in general. It says too that they are adapted from Yoshinosuke Horiuchi's SC-808, which was released free of charge with his published permission for free use and has no formal licence text |
| `rhodey`, `gabberkick`, `kalimba`, `rodeo`, `piano` | `supercollider/`, a file for each | MIT, as Sonic Pi's page says of its designs in general. The first four name a design published elsewhere that they were made from |
| `tb303`, `zawa`, `supersaw`, `prophet`, `hoover` | `overtone/…/retro.clj` | the Overtone designs' |
| `growl`, `hollow`, `dark_ambience` | `overtone/…/atmos.clj` | the Overtone designs' |
| `dsaw`, `mod_dsaw`, `subpulse` | `overtone/…/basic.clj` | the Overtone designs' |
| `blade` | `overtone/…/traditional.clj` | the Overtone designs' |
| `chipbass`, `chiplead`, `chipnoise` | `overtone/…/chiptune.clj` | the Overtone designs' |
| `pretty_bell`, `dull_bell` | `overtone/…/bell.clj` | the Overtone designs' |
| `noise`, `bnoise`, `cnoise`, `gnoise`, `pnoise` | `overtone/…/noise.clj` | the Overtone designs' |
| `tech_saws` | `overtone/…/tech.clj`, or `supercollider/tech_saws.scd`, written again from it | the Overtone designs' for the first; the short permission at the head of the second |

**The Overtone designs' licence** is the Eclipse Public License 2.0 or, as its Secondary License,
the GPL 2.0 or later with the Classpath Exception. On 28 November 2026 Sonic Pi's page named the
Eclipse licence alone. Files in that folder also have the short permission at their head.

The other synths (`beep`, `saw`, `fm`, `pluck`, `mod_tri` and the like) are played by the program's
own generators, with the names, options and defaults of Sonic Pi's. `internal/synth/tones.go` says
that its voices are modelled on Sonic Pi's designs; `dpulse` and `dtri` are played by it
(`overtone/…/basic.clj`).

**The piano's data** (`pianodata.go`, `pianonoise.go`) is measurements of Sonic Pi's piano, played
by SuperCollider's server. That piano is `MdaPiano` of sc3-plugins, by Dan Stowell, after the
mda Piano by Paul Kellett. Sonic Pi's page gives GPL 2.0 or later for the first.

## The effects

- **36 follow** `overtone/sonic-pi/src/sonic_pi/fx.clj`, under the Overtone designs' licence above.
  `record`, `scope_out`, `sound_out` and `sound_out_stereo`, which make no sound of their own, have
  the names and options of designs in that file too.
- **`ping_pong` and `krush` follow** `supercollider/ping_pong.scd` and `krush.scd`: MIT. The second
  says it was written again from the Overtone design.
- **`autotuner`** is a design of our own, by the comment in its file.
- **`bitcrusher`** also follows, in part, `Decimator` of sc3-plugins, whose licence file is the GPL's
  version 2. That is itself a port of a LADSPA plug-in by Steve Harris, whose file says "GPL".
- **`gverb`** has the options of its design; the room inside is our own, set by measurements of
  SuperCollider's `GVerb`.

The page of the [Sonic Pi module for susynth](https://github.com/CurtisD4q/susynth-sonicpi-module/blob/main/THIRD-PARTY.md),
which has the same effects, says more of each.

## The permission

Sonic Pi's `chord.rb`, `scale.rb`, both its files called `core.rb`, its Overtone designs and `tech_saws.scd` have this at their head:

> Copyright 2013, 2014, 2015, 2016 by Sam Aaron (http://sam.aaron.name).
> All rights reserved.
>
> Permission is granted for use, copying, modification, and
> distribution of modified versions of this work as long as this
> notice is included.

The years are those of `chord.rb`; some of the files name fewer.

## In the repository, not in the program

- `testdata/golden/sonicpi` has what Ruby says while each of Sonic Pi's 34 examples runs: the notes,
  their times and options. The examples are not here. They are under CC BY-SA 4.0, copyright Sam
  Aaron or the author each names.

## Downloaded only when asked

`susynth-sonicpi samples install` and `instruments install` fetch free libraries from where they are
kept. Each one's licence and credit are in `internal/packs/packs.go` and
`internal/instruments/instruments.go`, and are not all the same.

## Written here, by what the files say

- **Link** (`internal/link`) says it was written from the protocol on the wire, with no code from
  Ableton's library.
- **VST3** (`internal/plugin/vst3`) says it has no code from Steinberg's SDK. It follows the order and
  layout its headers declare.
- **CLAP** (`internal/plugin/clap`) says its structs mirror `clap.h`. Its header's licence was not
  looked up.
- **Ruby's libraries** (`internal/rubyvm/stdlib.rb`) says they were written here.

## Not confirmed

- The code here was not compared with SuperCollider's, Ableton's, Steinberg's, CLAP's or Ruby's. What
  is said to follow or not to follow them is what the comments here say.
- Which version of Sonic Pi the voices and effects were ported from is not recorded.
- The licences of the designs that `rhodey`, `gabberkick`, `kalimba` and `rodeo` were made from were
  not looked up where those were published.
- Nobody whose work is named here was asked anything.
