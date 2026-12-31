import { Circle, Path } from 'react-native-svg';

import { createIcon } from './create-icon';

// Inline SVGs from the web home page and its task completion button.
export const NextEventPlaceholderIcon = createIcon(
  <>
    <Path d="M16 2v3" />
    <Path d="M21 10.69V5a2 2 0 00-2-2H5a2 2 0 00-2 2v14a2 2 0 002 2h7.25" />
    <Path d="m22 21-1.875-1.875" />
    <Path d="M3 9h18" />
    <Path d="M8 2v3" />
    <Circle cx="18" cy="17" r="3" />
  </>,
  { size: 28 },
);

export const HomeSetlistsIcon = createIcon(
  <>
    <Path d="M16 5H3" />
    <Path d="M11 12H3" />
    <Path d="M16 19H3" />
    <Path d="M18 9v6" />
    <Path d="M21 12h-6" />
  </>,
);

export const HomeSongsIcon = createIcon(
  <>
    <Path d="M2 10v3" />
    <Path d="M6 6v11" />
    <Path d="M10 3v18" />
    <Path d="M14 8v7" />
    <Path d="M18 5v13" />
    <Path d="M22 10v3" />
  </>,
);

export const TaskOpenIcon = createIcon(
  <Circle cx="12" cy="12" r="10" />,
);

export const TaskCompleteIcon = createIcon(
  <>
    <Circle cx="12" cy="12" r="10" />
    <Path d="m8 12 3 3 5-6" />
  </>,
);
