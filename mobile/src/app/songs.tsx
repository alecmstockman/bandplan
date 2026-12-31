import { Link } from 'expo-router';
import { StatusBar } from 'expo-status-bar';
import { useState } from 'react';
import { FlatList, Pressable, StyleSheet, Text, TextInput, View } from 'react-native';
import { SafeAreaView } from 'react-native-safe-area-context';

import { BandPlanHeader } from '@/components/bandplan-header';
import { ExternalLink } from '@/components/external-link';
import { BackIcon, DownloadIcon, SetlistsAddIcon, SongsIcon } from '@/components/icons/shared-icons';
import { BandPlanWebURL, SampleBandName } from '@/constants/bandplan';
import { BandPlanColors as colors, MaxContentWidth } from '@/constants/theme';

type SampleSong = {
  id: string;
  title: string;
  album?: string;
  recordingBpm?: number;
  liveBpm?: number;
  key?: string;
  durationSeconds?: number;
};

const sampleSongs: SampleSong[] = [
  { id: 'after-the-overpass', title: 'After the Overpass', album: 'Paper Skylines', recordingBpm: 112, key: 'A minor', durationSeconds: 214 },
  { id: 'borrowed-headlights', title: 'Borrowed Headlights', album: 'Paper Skylines', liveBpm: 126, key: 'D', durationSeconds: 237 },
  { id: 'glass-mile', title: 'Glass Mile', album: 'Northbound', recordingBpm: 92, key: 'G', durationSeconds: 198 },
  { id: 'last-light-in-june', title: 'Last Light in June', album: 'Northbound', liveBpm: 104, key: 'E minor', durationSeconds: 266 },
  { id: 'off-the-map', title: 'Off the Map', recordingBpm: 138, durationSeconds: 185 },
  { id: 'quiet-on-the-roof', title: 'Quiet on the Roof', album: 'Paper Skylines', key: 'C' },
];

function SongRow({ song }: { song: SampleSong }) {
  const bpm = song.liveBpm ?? song.recordingBpm;
  const tempo = bpm ? `${bpm} ${song.liveBpm ? 'L BPM' : 'BPM'}` : '';
  const metadata = [tempo, song.key && `Key: ${song.key}`].filter(Boolean).join(' · ');
  const duration = song.durationSeconds == null
    ? null
    : `${Math.floor(song.durationSeconds / 60)}:${String(song.durationSeconds % 60).padStart(2, '0')}`;

  return (
    <View style={styles.songRow}>
      <View style={styles.artwork}>
        <SongsIcon size={30} color={colors.textPrimary} />
      </View>
      <View style={styles.songInfo}>
        <Text style={styles.songTitle}>{song.title}</Text>
        {song.album && <Text style={styles.albumTitle}>{song.album}</Text>}
        {metadata !== '' && <Text style={styles.metadata}>{metadata}</Text>}
      </View>
      {duration !== null && <Text style={styles.duration}>{duration}</Text>}
    </View>
  );
}

export default function SongsScreen() {
  const [query, setQuery] = useState('');
  const search = query.trim().toLowerCase();
  const songs = search === '' ? sampleSongs : sampleSongs.filter((song) =>
    [song.title, song.album, song.key, song.recordingBpm, song.liveBpm]
      .some((value) => value != null && String(value).toLowerCase().includes(search))
  );
  const count = `${songs.length} ${songs.length === 1 ? 'Song' : 'Songs'}`;

  return (
    <SafeAreaView style={styles.screen}>
      <StatusBar style="light" />
      <BandPlanHeader bandName={SampleBandName} />

      <View style={styles.page}>
        <View style={styles.pageTitle}>
          <Link href="/" dismissTo accessibilityLabel="Back to Home" asChild>
            <Pressable style={styles.iconButton}>
              <BackIcon size={30} color={colors.primaryLink} />
            </Pressable>
          </Link>
          <Text accessibilityRole="header" style={styles.heading}>Songs</Text>
          <View style={styles.pageTitleSpacer} />
        </View>

        <View style={styles.toolbar}>
          <Text accessibilityLiveRegion="polite" style={styles.count}>{count}</Text>
          <View style={styles.actions}>
            <ExternalLink
              href={`${BandPlanWebURL}/songs/itunes/query`}
              accessibilityLabel="Import songs on BandPlan web"
              asChild>
              <Pressable style={styles.iconButton}>
                <DownloadIcon size={28} color={colors.primaryLink} />
              </Pressable>
            </ExternalLink>
            <ExternalLink
              href={`${BandPlanWebURL}/song/create`}
              accessibilityLabel="Add a song on BandPlan web"
              asChild>
              <Pressable style={StyleSheet.flatten([styles.iconButton, styles.addButton])}>
                <SetlistsAddIcon size={26} color={colors.textPrimary} />
              </Pressable>
            </ExternalLink>
          </View>
        </View>

        <View style={styles.searchBox}>
          <TextInput
            accessibilityLabel="Search songs"
            autoCapitalize="none"
            autoCorrect={false}
            onChangeText={setQuery}
            placeholder="Search songs…"
            placeholderTextColor={colors.textMuted}
            returnKeyType="search"
            style={styles.searchInput}
            value={query}
          />
          {query.length > 0 && (
            <Pressable
              accessibilityLabel="Clear song search"
              accessibilityRole="button"
              onPress={() => setQuery('')}
              style={styles.clearButton}>
              <Text style={styles.link}>Clear</Text>
            </Pressable>
          )}
        </View>

        <View style={styles.preview}>
          <Text style={styles.metadata}>Sample library</Text>
          <ExternalLink href={`${BandPlanWebURL}/songs`} asChild>
            <Pressable style={styles.webLink}>
              <Text style={styles.link}>Open your library on the web</Text>
            </Pressable>
          </ExternalLink>
        </View>

        <FlatList
          contentContainerStyle={styles.list}
          data={songs}
          keyExtractor={(song) => song.id}
          keyboardShouldPersistTaps="handled"
          ListEmptyComponent={<Text style={styles.empty}>No songs match your search.</Text>}
          renderItem={({ item }) => <SongRow song={item} />}
          style={styles.listScroll}
        />
      </View>
    </SafeAreaView>
  );
}

const styles = StyleSheet.create({
  screen: {
    flex: 1,
    backgroundColor: colors.backgroundPage,
  },
  page: {
    flex: 1,
    width: '100%',
    maxWidth: MaxContentWidth,
    alignSelf: 'center',
  },
  pageTitle: {
    flexDirection: 'row',
    alignItems: 'center',
    borderBottomWidth: StyleSheet.hairlineWidth,
    borderColor: colors.border,
    paddingHorizontal: 16,
    paddingVertical: 2,
  },
  heading: {
    flex: 1,
    textAlign: 'center',
    color: colors.textPrimary,
    fontSize: 22,
    fontWeight: '600',
  },
  pageTitleSpacer: {
    width: 44,
  },
  toolbar: {
    flexDirection: 'row',
    alignItems: 'center',
    justifyContent: 'space-between',
    paddingHorizontal: 16,
    paddingVertical: 8,
    gap: 8,
  },
  count: {
    flexShrink: 1,
    color: colors.textPrimary,
    fontSize: 18,
  },
  actions: {
    flexDirection: 'row',
    gap: 8,
  },
  iconButton: {
    width: 44,
    minHeight: 44,
    alignItems: 'center',
    justifyContent: 'center',
  },
  addButton: {
    backgroundColor: colors.primaryDark,
    borderRadius: 8,
  },
  searchBox: {
    flexDirection: 'row',
    alignItems: 'center',
    marginHorizontal: 16,
    borderWidth: 1,
    borderRadius: 8,
    borderColor: colors.border,
    backgroundColor: colors.backgroundInput,
  },
  searchInput: {
    flex: 1,
    minHeight: 44,
    color: colors.textPrimary,
    fontSize: 17,
    paddingHorizontal: 12,
    paddingVertical: 8,
  },
  clearButton: {
    minHeight: 44,
    justifyContent: 'center',
    paddingHorizontal: 12,
  },
  preview: {
    flexDirection: 'row',
    flexWrap: 'wrap',
    alignItems: 'center',
    justifyContent: 'space-between',
    columnGap: 10,
    paddingHorizontal: 16,
  },
  webLink: {
    minHeight: 44,
    justifyContent: 'center',
  },
  link: {
    color: colors.primaryLink,
    fontWeight: '600',
  },
  listScroll: {
    flex: 1,
  },
  list: {
    paddingHorizontal: 16,
    paddingBottom: 24,
  },
  songRow: {
    minHeight: 82,
    flexDirection: 'row',
    alignItems: 'center',
    borderTopWidth: StyleSheet.hairlineWidth,
    borderColor: colors.border,
    paddingVertical: 8,
    gap: 12,
  },
  artwork: {
    width: 60,
    height: 60,
    justifyContent: 'center',
    alignItems: 'center',
    borderRadius: 16,
    backgroundColor: colors.primaryDark,
  },
  songInfo: {
    flex: 1,
    gap: 3,
  },
  songTitle: {
    color: colors.textPrimary,
    fontSize: 18,
    fontWeight: '600',
  },
  albumTitle: {
    color: colors.textSecondary,
    fontSize: 15,
  },
  metadata: {
    color: colors.textMuted,
    fontSize: 13,
  },
  duration: {
    color: colors.textSecondary,
    fontSize: 14,
    fontVariant: ['tabular-nums'],
  },
  empty: {
    paddingVertical: 24,
    textAlign: 'center',
    color: colors.textMuted,
  },
});
