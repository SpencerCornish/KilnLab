// Wording for the guided tours: one title and body per step. Step ids come from tours/keys.ts.
// Edit the text freely; see README.md for the markup. Only {community} and {platform} are filled in here.
import { TOUR_STEPS, type TourKey } from '../tours/keys'

export interface Step {
  title: string
  body: string
}
type StepsOf<K extends TourKey> = Record<(typeof TOUR_STEPS)[K][number], Step>
export type TourCopy = { [K in TourKey]: { title: string; steps: StepsOf<K> } }

export const tours: TourCopy = {
  'member-v1': {
    title: 'Welcome to KilnLab',
    steps: {
      firings: {
        title: 'What’s firing',
        body: `Firings you can join or follow are listed here, soonest first, with how full each kiln is. Tap one to see who's in.`,
      },
      propose: {
        title: 'Start a firing',
        body: `Nothing that suits your work? Propose a firing. It stays private until a kiln master accepts it.`,
      },
      request: {
        title: 'Ask for space',
        body: `On a firing that's open, tap **Request space** and say what you're firing and how much of the kiln it needs. A kiln master approves or declines.`,
      },
      dms: {
        title: 'Turn on DMs',
        body: `Approvals and "ready for pickup" messages arrive as direct messages on {platform}. If you don't get any, [turn on DMs](/help#turn-on-dms).`,
      },
      kiln: {
        title: 'At the kiln',
        body: `Scan the QR code on the kiln to see what's in it. Kiln masters start it; anyone signed in can tap **Unloaded** once the work is out.`,
      },
    },
  },
  'km-v1': {
    title: 'Kiln master basics',
    steps: {
      waiting: {
        title: 'Proposals waiting for you',
        body: `New proposals wait in this list for a kiln master. Every kiln master gets a DM about each one.`,
      },
      accept: {
        title: 'Accept or decline',
        body: `Open a proposal and tap **Accept & take this firing**. It becomes yours and is announced. Or decline it with a reason the proposer will see.`,
      },
      requests: {
        title: 'Decide requests',
        body: `When someone asks for space in a firing you own, you get a DM. **Approve** or **decline**, and add a note if it helps.`,
      },
      ownership: {
        title: 'You own it',
        body: `Routine messages go to the owner only. If you can't run a firing, use **Drop this firing** early so another kiln master can take over.`,
      },
      start: {
        title: 'Starting the kiln',
        body: `On the day, load the kiln, scan its QR code and tap **START FIRING**. The firing happens sometime that day, not at a set hour.`,
      },
    },
  },
  'propose-v1': {
    title: 'Proposing a firing',
    steps: {
      kiln: {
        title: 'Kiln and profile',
        body: `Pick the kiln, then a profile: a ready-made recipe with the type, cone and times filled in. Choose **Other** for something custom.`,
      },
      day: {
        title: 'Pick a day',
        body: `A firing books its day and the next one to cool, so leave a free day between firings. Days already taken are listed under the date.`,
      },
      private: {
        title: 'Who sees it',
        body: `Only you and the kiln masters see a proposal until one accepts it. If a matching firing is [waiting for more work](/help#waiting-firings), yours joins it.`,
      },
    },
  },
  'kiln-v1': {
    title: 'At the kiln',
    steps: {
      actions: {
        title: 'Your next step',
        body: `You only see the buttons that apply to you. Kiln masters start the kiln here; anyone signed in can mark it **Unloaded**.`,
      },
    },
  },
}
