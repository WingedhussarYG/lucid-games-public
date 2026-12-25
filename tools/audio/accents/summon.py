"""summon.py CLIPS_DIR OUT_DIR : packs the lines of the summoned units, one English recording for every language.
CLIPS_DIR holds <unit><0 select, 1 move, 2 attack>.wav. Writes sf-summon.pack and sf-summon.json."""
import json, re, subprocess, sys
from pathlib import Path

UNITS = {'star': 'starking', 'cit': 'boundless', 'iso': 'azuredragon', 'void': 'void', 'pla': 'bellator', 'eag': 'blackeagle', 'ship': 'naglfar'}
LINES = {
    'starking': ['Star King, ready for battle!', 'Full ahead! Bring her about!', 'All batteries, open fire! Break them!'],
    'boundless': ['The Boundless Citadel stands ready!', 'The fortress advances! Clear the path!', 'Unleash the great guns! Leave nothing standing!'],
    'azuredragon': ['Isolde, Queen of Mir, has come.', 'Spread your wings. We take the sky.', 'Burn them all. Leave only ashes.'],
    'void': ['I am Void.', 'I drift between your stars.', 'Fall into the dark, and be nothing.'],
    'bellator': ['Every world lies within our reach.', 'Shift the orbit. We are in no hurry.', 'Charge the core, and erase them.'],
    'blackeagle': ['The Black Eagle answers your call!', 'My claws are thirsty! Onward!', 'Tear them apart! No mercy!'],
    'naglfar': ['He who laughs has come for you all!', 'Hoist the skins! Haul away, you dead men!', 'All guns, fire! Hang them with the others!'],
}


def encode(path):
    heard = subprocess.run(['ffmpeg', '-hide_banner', '-i', str(path), '-af', 'loudnorm=print_format=json', '-f', 'null', '-'], capture_output=True, check=True).stderr.decode()
    gain = -16.5 - float(re.search(r'"input_i" : "([-\d.]+)', heard)[1])  # as loud as the lines of the factions
    return subprocess.run(['ffmpeg', '-v', 'error', '-i', str(path), '-af', f'volume={gain:.2f}dB,alimiter=limit=.9:level=0', '-c:a', 'libmp3lame', '-ar', '24000', '-ac', '1',
                           '-b:a', '32k', '-abr', '1', '-map_metadata', '-1', '-write_xing', '0', '-f', 'mp3', '-'], capture_output=True, check=True).stdout


if __name__ == '__main__':
    clips, out = Path(sys.argv[1]), Path(sys.argv[2])
    data, index = b'', {}
    for short, unit in UNITS.items():
        for i, order in enumerate('sma'):
            clip = encode(clips / f'{short}{i}.wav')
            index[f'{unit}-{order}'] = [len(data), len(clip)]
            data += clip
    (out / 'sf-summon.pack').write_bytes(data)
    (out / 'sf-summon.json').write_text(json.dumps(index, separators=(',', ':')))
    print(len(index), 'clips', len(data), 'bytes')
