import { Link } from 'expo-router';
import { StatusBar } from 'expo-status-bar';
import { useState, type ComponentType } from 'react';
import { Pressable, ScrollView, StyleSheet, Text, View } from 'react-native';
import { SafeAreaView } from 'react-native-safe-area-context';

import { BandPlanHeader } from '@/components/bandplan-header';
import { ExternalLink } from '@/components/external-link';
import type { IconProps } from '@/components/icons/create-icon';
import {
  HomeSetlistsIcon,
  HomeSongsIcon,
  NextEventPlaceholderIcon,
  TaskCompleteIcon,
  TaskOpenIcon,
} from '@/components/icons/home-icons';
import {
  CalendarSmallIcon,
  ChatIcon,
  ChecklistsIcon,
  ChevronRightIcon,
  ClockIcon,
  EventCalendarIcon,
  EventLocationIcon,
  UserDefaultImageIcon,
} from '@/components/icons/shared-icons';
import { BandPlanWebURL, SampleBandName } from '@/constants/bandplan';
import { BandPlanColors as colors, MaxContentWidth } from '@/constants/theme';

const shortcuts = [
  { label: 'Setlists', href: `${BandPlanWebURL}/setlists`, icon: HomeSetlistsIcon },
  { label: 'Songs', href: '/songs', icon: HomeSongsIcon },
  { label: 'Tasks', href: `${BandPlanWebURL}/todos`, icon: ChecklistsIcon },
  { label: 'Calendar', href: `${BandPlanWebURL}/calendar`, icon: EventCalendarIcon },
  { label: 'Chats', href: `${BandPlanWebURL}/chats`, icon: ChatIcon },
] as const;

const sampleChats = [
  { name: 'Band Chat', message: 'Jamie: I’ll bring the PA on Friday.', time: '12m', unread: true },
  { name: 'Show Planning', message: 'Sam: The venue confirmed load-in at 5.', time: '2h', unread: false },
];

const sampleTasks = [
  { id: 'setlist', name: 'Finalize the show setlist', due: 'Due Thursday' },
  { id: 'venue', name: 'Send input list to the venue', due: 'Due Friday' },
];

type SectionHeaderProps = {
  title: string;
  icon: ComponentType<IconProps>;
  path: string;
  linkLabel: string;
};

function SectionHeader({ title, icon: Icon, path, linkLabel }: SectionHeaderProps) {
  return (
    <View style={styles.sectionHeader}>
      <View style={styles.sectionTitle}>
        <Icon size={26} color={colors.primaryLink} />
        <Text accessibilityRole="header" style={styles.heading}>{title}</Text>
      </View>
      <ExternalLink
        href={`${BandPlanWebURL}${path}`}
        accessibilityLabel={`${linkLabel} on BandPlan web`}
        asChild>
        <Pressable style={styles.viewAll}>
          <Text style={styles.link}>View All</Text>
          <ChevronRightIcon size={14} color={colors.primaryLink} />
        </Pressable>
      </ExternalLink>
    </View>
  );
}

export default function HomeScreen() {
  const [completedTasks, setCompletedTasks] = useState<string[]>([]);

  return (
    <SafeAreaView style={styles.screen}>
      <StatusBar style="light" />
      <BandPlanHeader bandName={SampleBandName} />

      <ScrollView style={styles.scroll} contentContainerStyle={styles.content}>
        <Text style={styles.previewNote}>Sample dashboard · Some links open BandPlan on the web</Text>

        <View>
          <SectionHeader title="Next Event" icon={CalendarSmallIcon} path="/events" linkLabel="View all events" />
          <View style={styles.eventCard}>
            <View style={styles.eventBadge}>
              <NextEventPlaceholderIcon size={30} color={colors.primaryLink} />
            </View>
            <View style={styles.rowContent}>
              <Text style={styles.eventTitle}>Friday Night at The Foundry</Text>
              <View style={styles.eventDetail}>
                <ClockIcon size={16} color={colors.textMuted} />
                <Text style={[styles.secondary, styles.eventDetailText]}>Friday · 8:00–10:00 PM</Text>
              </View>
              <View style={styles.eventDetail}>
                <EventLocationIcon size={16} color={colors.textMuted} />
                <Text style={[styles.secondary, styles.eventDetailText]}>The Foundry · Nashville, TN</Text>
              </View>
            </View>
          </View>
        </View>

        <View>
          <SectionHeader title="Chats" icon={ChatIcon} path="/chats" linkLabel="View all chats" />
          {sampleChats.map((chat) => (
            <View key={chat.name} style={styles.listRow}>
              <View style={styles.avatar}>
                <UserDefaultImageIcon size={32} color={colors.textMuted} />
              </View>
              <View style={styles.rowContent}>
                <Text style={styles.rowTitle}>{chat.name}</Text>
                <Text style={styles.secondary}>{chat.message}</Text>
              </View>
              <View style={styles.chatStatus}>
                <Text style={styles.secondary}>{chat.time}</Text>
                {chat.unread && (
                  <View accessible accessibilityLabel="Unread" style={styles.unreadDot} />
                )}
              </View>
            </View>
          ))}
        </View>

        <View>
          <SectionHeader title="Tasks" icon={ChecklistsIcon} path="/todos" linkLabel="View all tasks" />
          {sampleTasks.map((task) => {
            const completed = completedTasks.includes(task.id);
            const TaskStatusIcon = completed ? TaskCompleteIcon : TaskOpenIcon;

            return (
              <Pressable
                key={task.id}
                accessibilityRole="checkbox"
                accessibilityLabel={`${task.name}, ${task.due}`}
                accessibilityState={{ checked: completed }}
                onPress={() => {
                  setCompletedTasks((previous) =>
                    previous.includes(task.id)
                      ? previous.filter((id) => id !== task.id)
                      : [...previous, task.id]
                  );
                }}
                style={({ pressed }) => [styles.listRow, pressed && styles.pressed]}>
                <TaskStatusIcon
                  style={styles.checkbox}
                  color={completed ? colors.primaryLink : colors.textMuted}
                />
                <View style={styles.rowContent}>
                  <Text style={[styles.rowTitle, completed && styles.completedText]}>{task.name}</Text>
                  <Text style={styles.secondary}>{task.due}</Text>
                </View>
              </Pressable>
            );
          })}
        </View>
      </ScrollView>

      <View style={styles.footer}>
        <View style={styles.shortcuts}>
          {shortcuts.map(({ label, href, icon: Icon }) => {
            const isNative = href === '/songs';
            const ShortcutLink = isNative ? Link : ExternalLink;

            return (
              <ShortcutLink
                key={href}
                href={href}
                accessibilityLabel={isNative ? label : `${label} on BandPlan web`}
                asChild>
                <Pressable style={styles.shortcut}>
                  <Icon size={36} color={colors.primaryLink} />
                  <Text style={styles.shortcutLabel}>{label}</Text>
                </Pressable>
              </ShortcutLink>
            );
          })}
        </View>
      </View>
    </SafeAreaView>
  );
}

const styles = StyleSheet.create({
  screen: {
    flex: 1,
    backgroundColor: colors.backgroundPage,
  },
  scroll: {
    flex: 1,
  },
  content: {
    alignSelf: 'center',
    width: '100%',
    maxWidth: MaxContentWidth,
    padding: 16,
    gap: 20,
  },
  previewNote: {
    color: colors.textMuted,
    fontSize: 13,
  },
  sectionHeader: {
    flexDirection: 'row',
    alignItems: 'center',
    justifyContent: 'space-between',
    gap: 8,
  },
  sectionTitle: {
    flex: 1,
    flexDirection: 'row',
    alignItems: 'center',
    gap: 8,
  },
  heading: {
    flexShrink: 1,
    color: colors.textPrimary,
    fontSize: 18,
    fontWeight: '700',
  },
  viewAll: {
    flexDirection: 'row',
    alignItems: 'center',
    minHeight: 44,
    gap: 4,
  },
  link: {
    color: colors.primaryLink,
    fontWeight: '600',
  },
  eventCard: {
    flexDirection: 'row',
    alignItems: 'center',
    gap: 12,
    backgroundColor: colors.backgroundCard,
    borderRadius: 10,
    padding: 12,
  },
  eventBadge: {
    width: 66,
    height: 66,
    alignItems: 'center',
    justifyContent: 'center',
    backgroundColor: colors.primaryMuted,
    borderRadius: 8,
  },
  eventTitle: {
    color: colors.textPrimary,
    fontSize: 20,
    fontWeight: '700',
  },
  eventDetail: {
    flexDirection: 'row',
    alignItems: 'center',
    gap: 6,
  },
  eventDetailText: {
    flexShrink: 1,
  },
  listRow: {
    minHeight: 60,
    flexDirection: 'row',
    alignItems: 'center',
    gap: 12,
    borderTopWidth: StyleSheet.hairlineWidth,
    borderColor: colors.border,
    paddingVertical: 8,
  },
  rowContent: {
    flex: 1,
    gap: 3,
  },
  rowTitle: {
    color: colors.textPrimary,
    fontSize: 16,
    fontWeight: '600',
  },
  secondary: {
    color: colors.textMuted,
    fontSize: 14,
  },
  avatar: {
    width: 42,
    height: 42,
    borderRadius: 21,
    alignItems: 'center',
    justifyContent: 'center',
    backgroundColor: colors.backgroundCard,
  },
  chatStatus: {
    alignItems: 'flex-end',
    gap: 6,
  },
  unreadDot: {
    width: 8,
    height: 8,
    borderRadius: 4,
    backgroundColor: colors.primaryLink,
  },
  checkbox: {
    marginHorizontal: 9,
  },
  completedText: {
    color: colors.textMuted,
    textDecorationLine: 'line-through',
  },
  footer: {
    backgroundColor: colors.backgroundPanel,
    borderTopWidth: StyleSheet.hairlineWidth,
    borderColor: colors.border,
  },
  shortcuts: {
    alignSelf: 'center',
    flexDirection: 'row',
    width: '100%',
    maxWidth: MaxContentWidth,
    paddingHorizontal: 4,
  },
  shortcut: {
    flex: 1,
    minWidth: 0,
    minHeight: 56,
    alignItems: 'center',
    justifyContent: 'center',
    gap: 4,
    paddingHorizontal: 4,
    paddingVertical: 6,
  },
  shortcutLabel: {
    color: colors.textPrimary,
    fontSize: 12,
    textAlign: 'center',
  },
  pressed: {
    opacity: 0.7,
  },
});
