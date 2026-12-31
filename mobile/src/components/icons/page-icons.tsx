import { Circle, Line, Path, Rect } from 'react-native-svg';

import { createIcon } from './create-icon';

// Inline SVGs from the web templates. Repeated artwork uses the same component.
// templates/todo/todo-partials.html:90
export const SaveIcon = createIcon(
  <>
    <Path d="M15.2 3a2 2 0 0 1 1.4.6l3.8 3.8a2 2 0 0 1 .6 1.4V19a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2z" />
    <Path d="M17 21v-7a1 1 0 0 0-1-1H8a1 1 0 0 0-1 1v7" />
    <Path d="M7 3v4a1 1 0 0 0 1 1h7" />
  </>,
);

// templates/bands/band-add.html:39
export const SquarePlusIcon = createIcon(
  <>
    <Rect width="18" height="18" x="3" y="3" rx="2" />
    <Path d="M8 12h8" />
    <Path d="M12 8v8" />
  </>,
);

// templates/bands/band-edit.html:47
export const SmilePlusIcon = createIcon(
  <>
    <Path d="M22 11v1a10 10 0 1 1-9-10" />
    <Path d="M8 14s1.5 2 4 2 4-2 4-2" />
    <Line x1="9" x2="9.01" y1="9" y2="9" />
    <Line x1="15" x2="15.01" y1="9" y2="9" />
    <Path d="M16 5h6" />
    <Path d="M19 2v6" />
  </>,
);

// templates/bands/band-edit.html:65
export const BandAvatarIcon = createIcon(
  <>
    <Path d="M17 21v-1a2 2 0 0 0-2-2H9a2 2 0 0 0-2 2v1" />
    <Path d="M19 10h1a2 2 0 0 1 2 2v1" />
    <Path d="M5 10H4a2 2 0 0 0-2 2v1" />
    <Circle cx="12" cy="11" r="3" />
    <Circle cx="18" cy="4" r="2" />
    <Circle cx="6" cy="4" r="2" />
  </>,
  { strokeWidth: 1.5 },
);

// templates/bands/band-edit.html:104
export const UsersRoundIcon = createIcon(
  <>
    <Path d="M16 21v-2a4 4 0 0 0-4-4H6a4 4 0 0 0-4 4v2" />
    <Path d="M16 3.128a4 4 0 0 1 0 7.744" />
    <Path d="M22 21v-2a4 4 0 0 0-3-3.87" />
    <Circle cx="9" cy="7" r="4" />
  </>,
);

// templates/bands/band-edit.html:125
export const MailIcon = createIcon(
  <>
    <Path d="m22 7-8.991 5.727a2 2 0 0 1-2.009 0L2 7" />
    <Rect x="2" y="4" width="20" height="16" rx="2" />
  </>,
);

// templates/bands/band-edit.html:145
export const GlobeIcon = createIcon(
  <>
    <Circle cx="12" cy="12" r="10" />
    <Path d="M12 2a14.5 14.5 0 0 0 0 20 14.5 14.5 0 0 0 0-20" />
    <Path d="M2 12h20" />
  </>,
);

// templates/bands/band-email-verification-sent.html:11
export const MailCheckIcon = createIcon(
  <>
    <Path d="M22 13.5V6a2 2 0 0 0-2-2H4a2 2 0 0 0-2 2v12a2 2 0 0 0 2 2h8.5" />
    <Path d="m22 7-8.991 5.727a2 2 0 0 1-2.009 0L2 7" />
    <Path d="m16 19 2 2 4-4" />
  </>,
);

// templates/bands/band.html:130
export const CircleCheckIcon = createIcon(
  <>
    <Path d="M20 6 9 17l-5-5" />
    <Circle cx="12" cy="12" r="10" />
  </>,
);

// templates/bands/band.html:181
export const ListFilterIcon = createIcon(
  <>
    <Path d="M3 6h18" />
    <Path d="M7 12h10" />
    <Path d="M10 18h4" />
  </>,
);

// templates/bands/band.html:197
export const GlobeMeridiansIcon = createIcon(
  <>
    <Circle cx="12" cy="12" r="10" />
    <Path d="M2 12h20" />
    <Path d="M12 2a15.3 15.3 0 0 1 0 20" />
    <Path d="M12 2a15.3 15.3 0 0 0 0 20" />
  </>,
);

// templates/breaks/break.html:45
export const CirclePauseIcon = createIcon(
  <>
    <Circle cx="12" cy="12" r="10" />
    <Line x1="10" x2="10" y1="15" y2="9" />
    <Line x1="14" x2="14" y1="15" y2="9" />
  </>,
);

// templates/breaks/break.html:81
export const StickyNoteIcon = createIcon(
  <>
    <Path d="M21 9a2.4 2.4 0 0 0-.706-1.706l-3.588-3.588A2.4 2.4 0 0 0 15 3H5a2 2 0 0 0-2 2v14a2 2 0 0 0 2 2h14a2 2 0 0 0 2-2z" />
    <Path d="M15 3v5a1 1 0 0 0 1 1h5" />
  </>,
);

// templates/calendar/calendar.html:40
export const ListFilterPlusIcon = createIcon(
  <>
    <Path d="M12 5H2" />
    <Path d="M6 12h12" />
    <Path d="M9 19h6" />
    <Path d="M16 5h6" />
    <Path d="M19 8V2" />
  </>,
);

// templates/checklists/checklist-create.html:228
export const ArrowUpFromLineIcon = createIcon(
  <>
    <Path d="m18 9-6-6-6 6" />
    <Path d="M12 3v14" />
    <Path d="M5 21h14" />
  </>,
);

// templates/checklists/checklist-create.html:231
export const ArrowDownFromLineIcon = createIcon(
  <>
    <Path d="M19 3H5" />
    <Path d="M12 21V7" />
    <Path d="m6 15 6 6 6-6" />
  </>,
);

// templates/checklists/checklist-partials.html:187
export const BoldCheckIcon = createIcon(
  <Path d="m5 12 4 4L19 6" />,
  { strokeWidth: 3 },
);

// templates/events/event-create.html:258
export const MapPinPenIcon = createIcon(
  <>
    <Path d="M17.97 9.304A8 8 0 0 0 2 10c0 4.69 4.887 9.562 7.022 11.468" />
    <Path d="M21.378 16.626a1 1 0 0 0-3.004-3.004l-4.01 4.012a2 2 0 0 0-.506.854l-.837 2.87a.5.5 0 0 0 .62.62l2.87-.837a2 2 0 0 0 .854-.506z" />
    <Circle cx="10" cy="10" r="3" />
  </>,
);

// templates/events/event-create.html:338
export const AlarmClockCheckIcon = createIcon(
  <>
    <Circle cx="12" cy="13" r="8" />
    <Path d="M5 3 2 6" />
    <Path d="m22 6-3-3" />
    <Path d="M6.38 18.7 4 21" />
    <Path d="M17.64 18.67 20 21" />
    <Path d="m9 13 2 2 4-4" />
  </>,
);

// templates/events/event-create.html:418
export const TicketsIcon = createIcon(
  <>
    <Path d="m3.173 8.18 11-5a2 2 0 0 1 2.647.993L18.56 8" />
    <Path d="M6 10V8" />
    <Path d="M6 14v1" />
    <Path d="M6 19v2" />
    <Rect x="2" y="8" width="20" height="13" rx="2" />
  </>,
);

// templates/events/event-create.html:456
export const LinkHorizontalIcon = createIcon(
  <>
    <Path d="M9 17H7A5 5 0 0 1 7 7h2" />
    <Path d="M15 7h2a5 5 0 1 1 0 10h-2" />
    <Line x1="8" x2="16" y1="12" y2="12" />
  </>,
);

// templates/events/event-invite-fields.html:3
export const InviteUsersIcon = createIcon(
  <>
    <Path d="M16 21v-2a4 4 0 0 0-4-4H6a4 4 0 0 0-4 4v2" />
    <Circle cx="9" cy="7" r="4" />
    <Path d="M22 21v-2a4 4 0 0 0-3-3.87" />
    <Path d="M16 3.13a4 4 0 0 1 0 7.75" />
  </>,
);

// templates/events/event.html:59
export const Clock7Icon = createIcon(
  <>
    <Circle cx="12" cy="12" r="10" />
    <Path d="M12 6v6l-2 4" />
  </>,
);

// templates/events/event.html:250
export const NotebookPenIcon = createIcon(
  <>
    <Path d="M13.4 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2v-7.4" />
    <Path d="M2 6h4" />
    <Path d="M2 10h4" />
    <Path d="M2 14h4" />
    <Path d="M2 18h4" />
    <Path d="M21.378 5.626a1 1 0 1 0-3.004-3.004l-5.01 5.012a2 2 0 0 0-.506.854l-.837 2.87a.5.5 0 0 0 .62.62l2.87-.837a2 2 0 0 0 .854-.506z" />
  </>,
);

// templates/events/events.html:542
export const RecurringEventIcon = createIcon(
  <Path d="m16 2 4 4-4 4M4 11V9a3 3 0 0 1 3-3h13M8 22l-4-4 4-4m12-1v2a3 3 0 0 1-3 3H4" />,
);

// templates/files/band-file.html:17
export const ExternalLinkIcon = createIcon(
  <>
    <Path d="M15 3h6v6" />
    <Path d="M10 14 21 3" />
    <Path d="M18 13v6a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V8a2 2 0 0 1 2-2h6" />
  </>,
);

// templates/files/files.html:66
export const SpotlightIcon = createIcon(
  <>
    <Path d="M15.295 19.562 16 22" />
    <Path d="m17 16 3.758 2.098" />
    <Path d="m19 12.5 3.026-.598" />
    <Path d="M7.61 6.3a3 3 0 0 0-3.92 1.3l-1.38 2.79a3 3 0 0 0 1.3 3.91l6.89 3.597a1 1 0 0 0 1.342-.447l3.106-6.211a1 1 0 0 0-.447-1.341z" />
    <Path d="M8 9V2" />
  </>,
);

// templates/goals/goals.html:99
export const DotIcon = createIcon(
  <Circle cx="12" cy="12" r="1" />,
);

// templates/partials/header.html:131
export const BellIcon = createIcon(
  <>
    <Path d="M10.268 21a2 2 0 0 0 3.464 0" />
    <Path d="M3.262 15.326A1 1 0 0 0 4 17h16a1 1 0 0 0 .74-1.673C19.41 13.956 18 12.499 18 8A6 6 0 0 0 6 8c0 4.499-1.411 5.956-2.738 7.326" />
  </>,
);

// templates/partials/left-sidebar.html:205
export const ShirtIcon = createIcon(
  <Path d="M20.38 3.46 16 2a4 4 0 0 1-8 0L3.62 3.46a2 2 0 0 0-1.34 2.23l.58 3.47a1 1 0 0 0 .99.84H6v10c0 1.1.9 2 2 2h8a2 2 0 0 0 2-2V10h2.15a1 1 0 0 0 .99-.84l.58-3.47a2 2 0 0 0-1.34-2.23z" />,
);

// templates/partials/right-sidebar.html:37
export const UserGroupIcon = createIcon(
  <>
    <Path d="M17 21v-1a2 2 0 00-2-2H9a2 2 0 00-2 2v1" />
    <Path d="M19 10h1a2 2 0 012 2v1" />
    <Path d="M5 10H4a2 2 0 00-2 2v1" />
    <Circle cx="12" cy="11" r="3" />
    <Circle cx="18" cy="4" r="2" />
    <Circle cx="6" cy="4" r="2" />
  </>,
);

// templates/partials/right-sidebar.html:68
export const ShieldUserIcon = createIcon(
  <>
    <Path d="M20 13c0 5-3.5 7.5-7.66 8.95a1 1 0 0 1-.67-.01C7.5 20.5 4 18 4 13V6a1 1 0 0 1 1-1c2 0 4.5-1.2 6.24-2.72a1.17 1.17 0 0 1 1.52 0C14.51 3.81 17 5 19 5a1 1 0 0 1 1 1z" />
    <Path d="M6.376 18.91a6 6 0 0 1 11.249.003" />
    <Circle cx="12" cy="11" r="4" />
  </>,
);

// templates/partials/right-sidebar.html:111
export const MessageSquareDiffIcon = createIcon(
  <>
    <Path d="M22 17a2 2 0 0 1-2 2H6.828a2 2 0 0 0-1.414.586l-2.202 2.202A.71.71 0 0 1 2 21.286V5a2 2 0 0 1 2-2h16a2 2 0 0 1 2 2z" />
    <Path d="M10 15h4" />
    <Path d="M10 9h4" />
    <Path d="M12 7v4" />
  </>,
);

// templates/profile/bands.html:77
export const KeyIcon = createIcon(
  <>
    <Circle cx="7.5" cy="15.5" r="5.5" />
    <Path d="m21 2-9.6 9.6" />
    <Path d="m15.5 7.5 2.3 2.3a1 1 0 0 0 1.4 0l2.1-2.1a1 1 0 0 0 0-1.4L19 4" />
  </>,
);

// templates/profile/bands.html:185
export const BandProfileIcon = createIcon(
  <>
    <Path d="M17 21v-1a2 2 0 0 0-2-2H9a2 2 0 0 0-2 2v1" />
    <Path d="M19 10h1a2 2 0 0 1 2 2v1" />
    <Path d="M5 10H4a2 2 0 0 0-2 2v1" />
    <Circle cx="12" cy="11" r="3" />
    <Circle cx="18" cy="4" r="2" />
    <Circle cx="6" cy="4" r="2" />
  </>,
);

// templates/profile/profile-edit.html:83
export const UserRoundIcon = createIcon(
  <>
    <Circle cx="12" cy="8" r="5" />
    <Path d="M20 21a8 8 0 0 0-16 0" />
  </>,
);

// templates/profile/profile.html:122
export const BadgeCheckIcon = createIcon(
  <>
    <Path d="M3.85 8.62a4 4 0 0 1 4.78-4.77 4 4 0 0 1 6.74 0 4 4 0 0 1 4.78 4.78 4 4 0 0 1 0 6.74 4 4 0 0 1-4.77 4.78 4 4 0 0 1-6.75 0 4 4 0 0 1-4.78-4.77 4 4 0 0 1 0-6.76Z" />
    <Path d="m16 9-5.5 5.5L8 12" />
  </>,
);

// templates/profile/settings.html:71
export const LockIcon = createIcon(
  <>
    <Rect width="18" height="11" x="3" y="11" rx="2" ry="2" />
    <Path d="M7 11V7a5 5 0 0 1 10 0v4" />
  </>,
  { strokeWidth: 2.5 },
);

// templates/profile/settings.html:106
export const UserXIcon = createIcon(
  <>
    <Path d="M16 21v-2a4 4 0 0 0-4-4H6a4 4 0 0 0-4 4v2" />
    <Circle cx="9" cy="7" r="4" />
    <Line x1="17" x2="22" y1="8" y2="13" />
    <Line x1="22" x2="17" y1="8" y2="13" />
  </>,
);

// templates/profile/settings.html:151
export const SettingsOutlineIcon = createIcon(
  <>
    <Path d="M9.671 4.136a2.34 2.34 0 0 1 4.659 0 2.34 2.34 0 0 0 3.319 1.915 2.34 2.34 0 0 1 2.33 4.033 2.34 2.34 0 0 0 0 3.831 2.34 2.34 0 0 1-2.33 4.033 2.34 2.34 0 0 0-3.319 1.915 2.34 2.34 0 0 1-4.659 0 2.34 2.34 0 0 0-3.32-1.915 2.34 2.34 0 0 1-2.33-4.033 2.34 2.34 0 0 0 0-3.831A2.34 2.34 0 0 1 6.35 6.051a2.34 2.34 0 0 0 3.319-1.915" />
    <Circle cx="12" cy="12" r="3" />
  </>,
);

// templates/profile/settings.html:192
export const ArrowDownUpIcon = createIcon(
  <>
    <Path d="m3 16 4 4 4-4" />
    <Path d="M7 20V4" />
    <Path d="m21 8-4-4-4 4" />
    <Path d="M17 4v16" />
  </>,
);

// templates/profile/settings.html:209
export const UserRoundGroupIcon = createIcon(
  <>
    <Path d="M17 21a5 5 0 00-10 0" />
    <Path d="M22 10.5a3.5 3.5 0 00-5.507-2.868" />
    <Path d="M7.507 7.632A3.5 3.5 0 002 10.5" />
    <Circle cx="12" cy="13" r="3" />
    <Circle cx="18.5" cy="4.5" r="2.5" />
    <Circle cx="5.5" cy="4.5" r="2.5" />
  </>,
);

// templates/profile/settings.html:256
export const BellHeavyIcon = createIcon(
  <>
    <Path d="M10.268 21a2 2 0 0 0 3.464 0" />
    <Path d="M3.262 15.326A1 1 0 0 0 4 17h16a1 1 0 0 0 .74-1.673C19.41 13.956 18 12.499 18 8A6 6 0 0 0 6 8c0 4.499-1.411 5.956-2.738 7.326" />
  </>,
  { strokeWidth: 2.5 },
);

// templates/profile/settings.html:274
export const SunMoonIcon = createIcon(
  <>
    <Path d="M12 2v2" />
    <Path d="M14.837 16.385a6 6 0 1 1-7.223-7.222c.624-.147.97.66.715 1.248a4 4 0 0 0 5.26 5.259c.589-.255 1.396.09 1.248.715" />
    <Path d="M16 12a4 4 0 0 0-4-4" />
    <Path d="m19 5-1.256 1.256" />
    <Path d="M20 12h2" />
  </>,
  { strokeWidth: 2.5 },
);

// templates/profile/settings.html:327
export const LinkHeavyIcon = createIcon(
  <>
    <Path d="M10 13a5 5 0 0 0 7.54.54l3-3a5 5 0 0 0-7.07-7.07l-1.72 1.71" />
    <Path d="M14 11a5 5 0 0 0-7.54-.54l-3 3a5 5 0 0 0 7.07 7.07l1.71-1.71" />
  </>,
  { strokeWidth: 2.5 },
);

// templates/profile/settings.html:344
export const SquareTextIcon = createIcon(
  <>
    <Rect width="18" height="18" x="3" y="3" rx="2" />
    <Path d="M7 8h8" />
    <Path d="M7 12h10" />
    <Path d="M7 16h6" />
  </>,
);

// templates/profile/settings.html:378
export const InfoHeavyIcon = createIcon(
  <>
    <Circle cx="12" cy="12" r="10" />
    <Path d="M12 16v-4" />
    <Path d="M12 8h.01" />
  </>,
  { strokeWidth: 2.5 },
);

// templates/setlists/setlist-info.html:11
export const SetlistInfoBackIcon = createIcon(
  <Path d="m15 5-7 7 7 7" />,
);

// templates/setlists/setlist-info.html:11
export const SetlistInfoPencilIcon = createIcon(
  <Path d="m15 5 4 4M4 20l5-1L20 8a2.8 2.8 0 0 0-4-4L5 15l-1 5Z" />,
);

// templates/setlists/setlist-info.html:11
export const SetlistInfoCalendarIcon = createIcon(
  <>
    <Rect x="3" y="5" width="18" height="16" rx="3" />
    <Path d="M7 3v4m10-4v4M3 11h18m-14 4h4m-4 3h7" />
  </>,
);

// templates/setlists/setlist-info.html:11
export const SetlistInfoListIcon = createIcon(
  <Path d="M9 6h12M9 12h12M9 18h12M3 6h1m-1 6h1m-1 6h1" />,
);

// templates/setlists/setlist-partials.html:133
export const ListOrderedIcon = createIcon(
  <>
    <Path d="M11 5h10" />
    <Path d="M11 12h10" />
    <Path d="M11 19h10" />
    <Path d="M4 4h1v5" />
    <Path d="M4 9h2" />
    <Path d="M6.5 20H3.4c0-1 2.6-1.925 2.6-3.5a1.5 1.5 0 0 0-2.6-1.02" />
  </>,
);

// templates/setlists/setlist-partials.html:149
export const TimerIcon = createIcon(
  <>
    <Line x1="10" x2="14" y1="2" y2="2" />
    <Line x1="12" x2="15" y1="14" y2="11" />
    <Circle cx="12" cy="14" r="8" />
  </>,
);

// templates/setlists/setlist-partials.html:166
export const RotateCwFadingClockIcon = createIcon(
  <>
    <Path d="M12 3a9.75 9.75 0 0 1 6.74 2.74" />
    <Path d="M18.74 5.74 21 8" />
    <Path d="M21 8V3" />
    <Path d="M7.5 19.794c-6-3.464-6-12.124 0-15.588" />
    <Path d="M7.5 4.206A9 9 0 0 1 12 3" />
    <Path d="M12 7v5l4 2" />
    <Path d="M14 20.775A9 9 0 0 1 12 21" />
    <Path d="M19 17.656a9 9 0 0 1-1.5 1.456" />
    <Path d="M21 12a9 9 0 0 1-.228 2" />
    <Path d="M21 8h-5" />
  </>,
);

// templates/setlists/setlist-partials.html:491
export const ArrowLeftRightIcon = createIcon(
  <>
    <Path d="M8 3 4 7l4 4" />
    <Path d="M4 7h16" />
    <Path d="m16 21 4-4-4-4" />
    <Path d="M20 17H4" />
  </>,
);

// templates/setlists/setlist-partials.html:1435
export const AudioWaveformIcon = createIcon(
  <Path d="M2 13a2 2 0 0 0 2-2V7a2 2 0 0 1 4 0v13a2 2 0 0 0 4 0V4a2 2 0 0 1 4 0v13a2 2 0 0 0 4 0v-4a2 2 0 0 1 2-2" />,
);

// templates/setlists/setlist-partials.html:1460
export const AudioLinesXIcon = createIcon(
  <>
    <Path d="M10 3v18" />
    <Path d="M14 8v6.35" />
    <Path d="m17 17 5 5" />
    <Path d="M18 5v8.1" />
    <Path d="M2 10v3" />
    <Path d="M22 10v3" />
    <Path d="m22 17-5 5" />
    <Path d="M6 6v11" />
  </>,
);

// templates/setlists/setlist-reorder.html:115
export const GripVerticalIcon = createIcon(
  <>
    <Circle cx="9" cy="12" r="1" />
    <Circle cx="9" cy="5" r="1" />
    <Circle cx="9" cy="19" r="1" />
    <Circle cx="15" cy="12" r="1" />
    <Circle cx="15" cy="5" r="1" />
    <Circle cx="15" cy="19" r="1" />
  </>,
);

// templates/songs/song-chart.html:68
export const CloseIcon = createIcon(
  <>
    <Path d="M18 6 6 18" />
    <Path d="m6 6 12 12" />
  </>,
);

// templates/songs/song-download.html:6
export const ZoomInIcon = createIcon(
  <>
    <Circle cx="11" cy="11" r="8" />
    <Path d="m21 21-4.3-4.3" />
    <Path d="M9 11h4" />
    <Path d="M11 9v4" />
  </>,
);

// templates/songs/song.html:138
export const FilePlusCornerIcon = createIcon(
  <>
    <Path d="M11.35 22H6a2 2 0 0 1-2-2V4a2 2 0 0 1 2-2h8a2.4 2.4 0 0 1 1.706.706l3.588 3.588A2.4 2.4 0 0 1 20 8v5.35" />
    <Path d="M14 2v5a1 1 0 0 0 1 1h5" />
    <Path d="M14 19h6" />
    <Path d="M17 16v6" />
  </>,
);

// templates/songs/songs-partials.html:3
export const CircleCheckOutlineIcon = createIcon(
  <>
    <Circle cx="12" cy="12" r="10" />
    <Path d="m16 9-5.5 5.5L8 12" />
  </>,
);
