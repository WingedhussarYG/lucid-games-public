// One shared set of tunes for every people, shuffled without end. The title tune, victory and defeat are the only others.
const shared = {
  realm: ['west', 'central', 'med', 'roman', 'nordic', 'easteu', 'war-europe', 'war-north'],
  galaxy: ['powers', 'holy', 'crown', 'machine', 'tribe', 'war-powers', 'war-holy', 'war-crown'],
};
/** @param {'realm'|'galaxy'} home */
export function scenesFor(home) {
  return {
    menu: {tracks: [home === 'galaxy' ? 'galaxy-theme' : 'realm-menu']},
    play: {tracks: shared[home].map(t => `${home}-${t}`), gap: 4},
    won: {tracks: [home + '-won'], once: true, fade: .8},
    lost: {tracks: [home + '-lost'], once: true, fade: .8},
  };
}
