import { Circle, Path, Rect } from 'react-native-svg';

import { createIcon } from './create-icon';

// Shared SVGs from templates/partials/svg.html.
export const UserIcon = createIcon(
  <>
    <Path d="M19 21v-2a4 4 0 0 0-4-4H9a4 4 0 0 0-4 4v2" />
    <Circle cx="12" cy="7" r="4" />
  </>,
);

export const UserDefaultImageIcon = createIcon(
  <>
    <Path d="M19 21v-2a4 4 0 0 0-4-4H9a4 4 0 0 0-4 4v2" />
    <Circle cx="12" cy="7" r="4" />
  </>,
  { viewBox: '-4 -4 32 32' },
);

export const ChatDefaultImageIcon = createIcon(
  <>
    <Path d="M16 10a2 2 0 0 1-2 2H6.828a2 2 0 0 0-1.414.586l-2.202 2.202A.71.71 0 0 1 2 14.286V4a2 2 0 0 1 2-2h10a2 2 0 0 1 2 2z" />
    <Path d="M20 9a2 2 0 0 1 2 2v10.286a.71.71 0 0 1-1.212.502l-2.202-2.202A2 2 0 0 0 17.172 19H10a2 2 0 0 1-2-2v-1" />
  </>,
  { viewBox: '-4 -4 32 32' },
);

export const HamburgerMenuIcon = createIcon(
  <>
    <Path d="M4 5h16" />
    <Path d="M4 12h16" />
    <Path d="M4 19h16" />
  </>,
  { size: 40, strokeWidth: 2.5 },
);

export const LeftMenuCloseIcon = createIcon(
  <Path d="m15 18-6-6 6-6" />,
  { size: 44, strokeWidth: 2.5 },
);

export const LeftMenuOpenChevronIcon = createIcon(
  <Path d="m6 9 6 6 6-6" />,
  { size: 20 },
);

export const RightMenuCloseIcon = createIcon(
  <Path d="m9 18 6-6-6-6" />,
  { size: 44, strokeWidth: 2.5 },
);

export const HomeIcon = createIcon(
  <>
    <Path d="M15 21v-8a1 1 0 0 0-1-1h-4a1 1 0 0 0-1 1v8" />
    <Path d="M3 10a2 2 0 0 1 .709-1.528l7-6a2 2 0 0 1 2.582 0l7 6A2 2 0 0 1 21 10v9a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2z" />
  </>,
);

export const ChevronRightIcon = createIcon(
  <Path d="m9 18 6-6-6-6" />,
  { size: 28, strokeWidth: 2.5 },
);

export const ChatIcon = createIcon(
  <>
    <Path d="M16 10a2 2 0 0 1-2 2H6.828a2 2 0 0 0-1.414.586l-2.202 2.202A.71.71 0 0 1 2 14.286V4a2 2 0 0 1 2-2h10a2 2 0 0 1 2 2z" />
    <Path d="M20 9a2 2 0 0 1 2 2v10.286a.71.71 0 0 1-1.212.502l-2.202-2.202A2 2 0 0 0 17.172 19H10a2 2 0 0 1-2-2v-1" />
  </>,
);

export const SongsIcon = createIcon(
  <>
    <Circle cx="12" cy="12" r="10" />
    <Circle cx="12" cy="12" r="2" />
  </>,
);

export const HelpIcon = createIcon(
  <>
    <Circle cx="12" cy="12" r="10" />
    <Path d="M9.09 9a3 3 0 0 1 5.83 1c0 2-3 3-3 3" />
    <Path d="M12 17h.01" />
  </>,
  { size: 28 },
);

export const AddIcon = createIcon(
  <>
    <Path d="M15.2 3a2 2 0 0 1 1.4.6l3.8 3.8a2 2 0 0 1 .6 1.4V19a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2z" />
    <Path d="M17 21v-7a1 1 0 0 0-1-1H8a1 1 0 0 0-1 1v7" />
    <Path d="M7 3v4a1 1 0 0 0 1 1h7" />
  </>,
  { size: 32, strokeWidth: 1.5 },
);

export const SetlistsIcon = createIcon(
  <>
    <Path d="M21 5H3" />
    <Path d="M10 12H3" />
    <Path d="M10 19H3" />
    <Path d="M15 12.003a1 1 0 0 1 1.517-.859l4.997 2.997a1 1 0 0 1 0 1.718l-4.997 2.997a1 1 0 0 1-1.517-.86z" />
  </>,
);

export const SetlistsAddIcon = createIcon(
  <>
    <Path d="M5 12h14" />
    <Path d="M12 5v14" />
  </>,
);

export const PromotionIcon = createIcon(
  <>
    <Path d="M12 2a10 10 0 0 1 7.38 16.75" />
    <Path d="M12 8v8" />
    <Path d="M16 12H8" />
    <Path d="M2.5 8.875a10 10 0 0 0-.5 3" />
    <Path d="M2.83 16a10 10 0 0 0 2.43 3.4" />
    <Path d="M4.636 5.235a10 10 0 0 1 .891-.857" />
    <Path d="M8.644 21.42a10 10 0 0 0 7.631-.38" />
  </>,
);

export const MusicIcon = createIcon(
  <>
    <Path d="M9 18V5l12-2v13" />
    <Circle cx="6" cy="18" r="3" />
    <Circle cx="18" cy="16" r="3" />
  </>,
);

export const ProductivityIcon = createIcon(
  <>
    <Circle cx="12" cy="12" r="10" />
    <Circle cx="12" cy="12" r="6" />
    <Circle cx="12" cy="12" r="2" />
  </>,
);

export const GoalsIcon = createIcon(
  <>
    <Path d="M10 14.66V17a1 1 0 0 1-1 1 2 2 0 0 0-2 2v2" />
    <Path d="M14 14.66V17a1 1 0 0 0 1 1 2 2 0 0 1 2 2v2" />
    <Path d="M17.916 10H19.5A2.5 2.5 0 0 0 22 7.5V5a1 1 0 0 0-1-1h-3" />
    <Path d="M4 22h16" />
    <Path d="M6 9a6 6 0 0 0 12 0V3a1 1 0 0 0-1-1H7a1 1 0 0 0-1 1z" />
    <Path d="M6.084 10H4.5A2.5 2.5 0 0 1 2 7.5V5a1 1 0 0 1 1-1h3" />
  </>,
);

export const ToDoIcon = createIcon(
  <>
    <Path d="M3 5h.01" />
    <Path d="M3 12h.01" />
    <Path d="M3 19h.01" />
    <Path d="M8 5h13" />
    <Path d="M8 12h13" />
    <Path d="M8 19h13" />
  </>,
);

export const ChecklistsIcon = createIcon(
  <>
    <Path d="M13 5h8" />
    <Path d="M13 12h8" />
    <Path d="M13 19h8" />
    <Path d="m3 17 2 2 4-4" />
    <Rect x="3" y="4" width="6" height="6" rx="1" />
  </>,
);

export const CalendarSmallIcon = createIcon(
  <>
    <Path d="M8 2v4" />
    <Path d="M16 2v4" />
    <Rect width="18" height="18" x="3" y="4" rx="2" />
    <Path d="M3 10h18" />
    <Path d="M8 14h.01" />
    <Path d="M12 14h.01" />
    <Path d="M16 14h.01" />
    <Path d="M8 18h.01" />
    <Path d="M12 18h.01" />
    <Path d="M16 18h.01" />
  </>,
  { size: 20 },
);

export const CalendarIcon = createIcon(
  <>
    <Path d="M8 2v4" />
    <Path d="M16 2v4" />
    <Rect width="18" height="18" x="3" y="4" rx="2" />
    <Path d="M3 10h18" />
    <Path d="M8 14h.01" />
    <Path d="M12 14h.01" />
    <Path d="M16 14h.01" />
    <Path d="M8 18h.01" />
    <Path d="M12 18h.01" />
    <Path d="M16 18h.01" />
  </>,
);

export const EventsIcon = createIcon(
  <>
    <Path d="M16 14v2.2l1.6 1" />
    <Path d="M16 2v4" />
    <Path d="M21 7.5V6a2 2 0 0 0-2-2H5a2 2 0 0 0-2 2v14a2 2 0 0 0 2 2h3.5" />
    <Path d="M3 10h5" />
    <Path d="M8 2v4" />
    <Circle cx="16" cy="16" r="6" />
  </>,
);

export const FilesIcon = createIcon(
  <Path d="M20 20a2 2 0 0 0 2-2V8a2 2 0 0 0-2-2h-7.9a2 2 0 0 1-1.69-.9L9.6 3.9A2 2 0 0 0 7.93 3H4a2 2 0 0 0-2 2v13a2 2 0 0 0 2 2Z" />,
);

export const EventCalendarIcon = createIcon(
  <>
    <Path d="M8 2v3" />
    <Path d="M16 2v3" />
    <Rect x="3" y="3" width="18" height="18" rx="2" />
    <Path d="M3 9h18" />
  </>,
  { size: 16 },
);

export const EventLocationIcon = createIcon(
  <>
    <Path d="M20 10c0 4.993-5.539 10.193-7.399 11.799a1 1 0 0 1-1.202 0C9.539 20.193 4 14.993 4 10a8 8 0 0 1 16 0" />
    <Circle cx="12" cy="10" r="3" />
  </>,
  { size: 16 },
);

export const ClockIcon = createIcon(
  <>
    <Circle cx="12" cy="12" r="10" />
    <Path d="M12 6v6l4 2" />
  </>,
  { size: 20 },
);

export const InfoIcon = createIcon(
  <>
    <Circle cx="12" cy="12" r="10" />
    <Path d="M12 16v-4" />
    <Path d="M12 8h.01" />
  </>,
);

export const LinkIcon = createIcon(
  <>
    <Path d="M10 13a5 5 0 0 0 7.54.54l3-3a5 5 0 0 0-7.07-7.07l-1.72 1.71" />
    <Path d="M14 11a5 5 0 0 0-7.54-.54l-3 3a5 5 0 0 0 7.07 7.07l1.71-1.71" />
  </>,
);

export const ShareIcon = createIcon(
  <>
    <Path d="M12 2v13" />
    <Path d="m16 6-4-4-4 4" />
    <Path d="M4 12v8a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2v-8" />
  </>,
  { size: 20 },
);

export const PdfIcon = createIcon(
  <>
    <Path d="M6 22a2 2 0 0 1-2-2V4a2 2 0 0 1 2-2h8a2.4 2.4 0 0 1 1.704.706l3.588 3.588A2.4 2.4 0 0 1 20 8v12a2 2 0 0 1-2 2z" />
    <Path d="M14 2v5a1 1 0 0 0 1 1h5" />
    <Path d="M10 9H8" />
    <Path d="M16 13H8" />
    <Path d="M16 17H8" />
  </>,
  { size: 20 },
);

export const CloudIcon = createIcon(
  <>
    <Path d="M12 13v8" />
    <Path d="M4 14.899A7 7 0 1 1 15.71 8h1.79a4.5 4.5 0 0 1 2.5 8.242" />
    <Path d="m8 17 4-4 4 4" />
  </>,
  { size: 48 },
);

export const SettingsIcon = createIcon(
  <>
    <Path d="M9.671 4.136a2.34 2.34 0 0 1 4.659 0 2.34 2.34 0 0 0 3.319 1.915 2.34 2.34 0 0 1 2.33 4.033 2.34 2.34 0 0 0 0 3.831 2.34 2.34 0 0 1-2.33 4.033 2.34 2.34 0 0 0-3.319 1.915 2.34 2.34 0 0 1-4.659 0 2.34 2.34 0 0 0-3.32-1.915 2.34 2.34 0 0 1-2.33-4.033 2.34 2.34 0 0 0 0-3.831A2.34 2.34 0 0 1 6.35 6.051a2.34 2.34 0 0 0 3.319-1.915" />
    <Circle cx="12" cy="12" r="3" />
  </>,
  { strokeWidth: 2.5 },
);

export const UploadImageIcon = createIcon(
  <>
    <Path d="M10.3 21H5a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h14a2 2 0 0 1 2 2v10l-3.1-3.1a2 2 0 0 0-2.814.014L6 21" />
    <Path d="m14 19.5 3-3 3 3" />
    <Path d="M17 22v-5.5" />
    <Circle cx="9" cy="9" r="2" />
  </>,
);

export const DeleteAllIcon = createIcon(
  <>
    <Path d="M10 11v6" />
    <Path d="M14 11v6" />
    <Path d="M19 6v14a2 2 0 0 1-2 2H7a2 2 0 0 1-2-2V6" />
    <Path d="M3 6h18" />
    <Path d="M8 6V4a2 2 0 0 1 2-2h4a2 2 0 0 1 2 2v2" />
  </>,
  { strokeWidth: 2.5 },
);

export const LogoutIcon = createIcon(
  <>
    <Path d="m16 17 5-5-5-5" />
    <Path d="M21 12H9" />
    <Path d="M9 21H5a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h4" />
  </>,
  { strokeWidth: 2.5 },
);

export const EditIcon = createIcon(
  <>
    <Path d="M21.174 6.812a1 1 0 0 0-3.986-3.987L3.842 16.174a2 2 0 0 0-.5.83l-1.321 4.352a.5.5 0 0 0 .623.622l4.353-1.32a2 2 0 0 0 .83-.497z" />
    <Path d="m15 5 4 4" />
  </>,
);

export const OptionsIcon = createIcon(
  <>
    <Circle cx="12" cy="12" r="1" />
    <Circle cx="12" cy="5" r="1" />
    <Circle cx="12" cy="19" r="1" />
  </>,
);

export const OptionsLargeIcon = createIcon(
  <>
    <Circle cx="12" cy="12" r="1" />
    <Circle cx="12" cy="5" r="1" />
    <Circle cx="12" cy="19" r="1" />
  </>,
  { size: 32, strokeWidth: 3 },
);

export const BackIcon = createIcon(
  <Path d="m15 18-6-6 6-6" />,
  { size: 36 },
);

export const BackLargeIcon = createIcon(
  <Path d="m15 18-6-6 6-6" />,
  { size: 44, strokeWidth: 2.5 },
);

export const CopyIcon = createIcon(
  <>
    <Rect width="14" height="14" x="8" y="8" rx="2" ry="2" />
    <Path d="M4 16c-1.1 0-2-.9-2-2V4c0-1.1.9-2 2-2h10c1.1 0 2 .9 2 2" />
  </>,
  { size: 20 },
);

export const CheckmarkIcon = createIcon(
  <Path d="M20 6 9 17l-5-5" />,
  { size: 20 },
);

export const OptionsHorizontalIcon = createIcon(
  <>
    <Circle cx="12" cy="12" r="1" />
    <Circle cx="19" cy="12" r="1" />
    <Circle cx="5" cy="12" r="1" />
  </>,
  { size: 20, strokeWidth: 3 },
);

export const DownloadIcon = createIcon(
  <>
    <Path d="M12 15V3" />
    <Path d="M21 15v4a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-4" />
    <Path d="m7 10 5 5 5-5" />
  </>,
  { size: 28 },
);

export const WriteIcon = createIcon(
  <>
    <Path d="M12 3H5a2 2 0 0 0-2 2v14a2 2 0 0 0 2 2h14a2 2 0 0 0 2-2v-7" />
    <Path d="M18.375 2.625a1 1 0 0 1 3 3l-9.013 9.014a2 2 0 0 1-.853.505l-2.873.84a.5.5 0 0 1-.62-.62l.84-2.873a2 2 0 0 1 .506-.852z" />
  </>,
  { size: 20 },
);

export const ImageIcon = createIcon(
  <>
    <Path d="M16 5h6" />
    <Path d="M19 2v6" />
    <Path d="M21 11.5V19a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h7.5" />
    <Path d="m21 15-3.086-3.086a2 2 0 0 0-2.828 0L6 21" />
    <Circle cx="9" cy="9" r="2" />
  </>,
  { size: 20 },
);

export const NotesIcon = createIcon(
  <>
    <Path d="M8 2v4" />
    <Path d="M12 2v4" />
    <Path d="M16 2v4" />
    <Rect width="16" height="18" x="4" y="4" rx="2" />
    <Path d="M8 10h6" />
    <Path d="M8 14h8" />
    <Path d="M8 18h5" />
  </>,
  { size: 20 },
);

export const MembersIcon = createIcon(
  <>
    <Path d="M18 21a8 8 0 0 0-16 0" />
    <Circle cx="10" cy="8" r="5" />
    <Path d="M22 20c0-3.37-2-6.5-4-8a5 5 0 0 0-.45-8.3" />
  </>,
);

export const ReplyIcon = createIcon(
  <>
    <Path d="M20 18v-2a4 4 0 0 0-4-4H4" />
    <Path d="m9 17-5-5 5-5" />
  </>,
);

export const PinIcon = createIcon(
  <>
    <Path d="M12 17v5" />
    <Path d="M9 10.76a2 2 0 0 1-1.11 1.79l-1.78.9A2 2 0 0 0 5 15.24V16a1 1 0 0 0 1 1h12a1 1 0 0 0 1-1v-.76a2 2 0 0 0-1.11-1.79l-1.78-.9A2 2 0 0 1 15 10.76V7a1 1 0 0 1 1-1 2 2 0 0 0 0-4H8a2 2 0 0 0 0 4 1 1 0 0 1 1 1z" />
  </>,
);

export const TrashIcon = createIcon(
  <>
    <Path d="M10 11v6" />
    <Path d="M14 11v6" />
    <Path d="M19 6v14a2 2 0 0 1-2 2H7a2 2 0 0 1-2-2V6" />
    <Path d="M3 6h18" />
    <Path d="M8 6V4a2 2 0 0 1 2-2h4a2 2 0 0 1 2 2v2" />
  </>,
);

export const FilterIcon = createIcon(
  <>
    <Path d="M10 5H3" />
    <Path d="M12 19H3" />
    <Path d="M14 3v4" />
    <Path d="M16 17v4" />
    <Path d="M21 12h-9" />
    <Path d="M21 19h-5" />
    <Path d="M21 5h-7" />
    <Path d="M8 10v4" />
    <Path d="M8 12H3" />
  </>,
  { size: 36 },
);
