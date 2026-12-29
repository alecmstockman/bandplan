package templates

import (
	"bandplan/internal/models"
	"fmt"
	"html"
	"html/template"
	"log"
	"net/url"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
)

var funcMap = template.FuncMap{
	"linkifyNotes": LinkifyNotes,
	"add": func(a, b int) int {
		return a + b
	},
	"printText": func(text string) string {
		log.Println("\n", text)
		return text
	},
	"formatDuration": func(totalSeconds int) string {
		minutes := totalSeconds / 60
		seconds := totalSeconds % 60

		return fmt.Sprintf("%d:%02d", minutes, seconds)
	},
	"formatMinutes": func(totalSeconds int) int {
		minutes := totalSeconds / 60
		return minutes
	},
	"formatSeconds": func(totalSeconds int) int {
		seconds := totalSeconds % 60
		return seconds
	},
	"formatReleaseDate": func(releaseDate time.Time) string {
		if releaseDate.IsZero() {
			return ""
		}
		return releaseDate.Format("2006-01-02")
	},
	"formatDateValue": func(value *time.Time, timeZone ...string) string {
		if value == nil || value.IsZero() {
			return ""
		}
		if len(timeZone) > 0 {
			if location, err := time.LoadLocation(timeZone[0]); err == nil {
				return value.In(location).Format("2006-01-02")
			}
		}
		return value.Format("2006-01-02")
	},
	"stringValue": func(value *string) string {
		if value == nil {
			return ""
		}
		return *value
	},
	"capitalizeBandName": func(bandName string) string {
		if bandName == "" {
			return ""
		}
		splitName := strings.Split(bandName, " ")
		res := ""

		for _, word := range splitName {
			w := strings.ToUpper(word[:1]) + word[1:] + " "
			res += w
		}
		return strings.TrimSpace(res)
	},
	"capitalizeEventHeader": func(title models.EventType) string {
		stringTitle := fmt.Sprintf("%v", title)

		splitName := strings.Split(stringTitle, " ")
		res := ""

		for _, word := range splitName {
			w := strings.ToUpper(word[:1]) + word[1:] + " "
			res += w
		}

		if strings.TrimSpace(res) == "None" {
			return "Event"
		}
		return strings.TrimSpace(res)
	},
	"boolToYesNo": func(value bool) string {
		if value == true {
			return "Yes"
		} else {
			return "No"
		}
	},
	"songArtworkURL": func(artworkPath, size string) string {
		artwork, err := url.Parse(artworkPath)
		if err != nil || !strings.Contains(artwork.Path, "/song-images/") {
			mediumPath := strings.ReplaceAll(artworkPath, "100x100", "500x500")
			return mediumPath
		}
		return artwork.JoinPath(size + ".webp").String()
	},
	"smallImagePath": func(dir string) string {
		return dir + "/small.webp"
	},
	"mediumImagePath": func(dir string) string {
		return dir + "/medium.webp"
	},
	"largeImagePath": func(dir string) string {
		return dir + "/large.webp"
	},
	"trimSpace": func(text string) string {
		return strings.TrimSpace(text)
	},
	"formatTime": func(date time.Time) string {
		return date.Format("3:04 PM")
	},
	"formatTimeWithTimeZone": func(date time.Time, timeZone string) string {

		location, err := time.LoadLocation(timeZone)
		if err != nil {
			return date.Format("3:04 PM")
		}
		return date.In(location).Format("3:04 PM")
	},
	"formatTimeRelative": func(date time.Time, timeZone string) string {

		location, err := time.LoadLocation(timeZone)
		if err != nil {
			return date.Format("3:04 PM")
		}
		adjustedDate := date.In(location)

		now := time.Now().In(location)
		midnight := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())

		oneDayAgo := midnight.AddDate(0, 0, -1)
		twoDaysAgo := midnight.AddDate(0, 0, -2)
		threeDaysAgo := midnight.AddDate(0, 0, -3)

		thisYear := time.Date(
			now.Year(),
			time.January,
			1,
			0, 0, 0, 0,
			now.Location(),
		)

		switch {
		case !adjustedDate.Before(midnight):
			return adjustedDate.Format("3:04 PM")
		case !adjustedDate.Before(oneDayAgo):
			return "Yesterday"
		case !adjustedDate.Before(twoDaysAgo):
			return "2 Days Ago"
		case !adjustedDate.Before(threeDaysAgo):
			return "3 Days Ago"
		case adjustedDate.Before(thisYear):
			return adjustedDate.Format("1/02/2006")
		default:
			return adjustedDate.Format("1/2")
		}
	},
	"formatChatTimeRelative": func(date time.Time, timezone string) string {
		location, err := time.LoadLocation(timezone)
		if err != nil {
			return date.Format("3:04 PM")
		}

		adjustedDate := date.In(location)

		now := time.Now().In(location)
		midnight := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())

		oneDayAgo := midnight.AddDate(0, 0, -1)
		twoDaysAgo := midnight.AddDate(0, 0, -2)
		threeDaysAgo := midnight.AddDate(0, 0, -3)

		thisYear := time.Date(
			now.Year(),
			time.January,
			1,
			0, 0, 0, 0,
			now.Location(),
		)

		switch {
		case !adjustedDate.Before(midnight):
			return adjustedDate.Format("3:04 PM")
		case !adjustedDate.Before(oneDayAgo):
			return "Yesterday"
		case !adjustedDate.Before(twoDaysAgo):
			return "2 Days Ago"
		case !adjustedDate.Before(threeDaysAgo):
			return "3 Days Ago"
		case adjustedDate.Before(thisYear):
			return adjustedDate.Format("1/02/2006")
		default:
			return adjustedDate.Format("1/2")
		}
	},
	"formatNotifTimeRelative": func(date time.Time, timezone string) string {
		location, err := time.LoadLocation(timezone)
		if err != nil {
			location = time.UTC
		}

		adjustedDate := date.In(location)
		now := time.Now().In(location)
		midnight := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())

		if !adjustedDate.Before(midnight) {
			elapsed := now.Sub(adjustedDate)
			minutes := int(elapsed / time.Minute)
			switch {
			case minutes < 1:
				return "Just now"
			case minutes < 5:
				return fmt.Sprintf("%dm", minutes)
			case minutes < 30:
				return fmt.Sprintf("%dm", minutes/5*5)
			case minutes < 45:
				return "30m"
			case minutes < 60:
				return "45m"
			case minutes < 120:
				return "1h"
			default:
				return fmt.Sprintf("%dh", int(elapsed/time.Hour))
			}
		}

		today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
		createdDay := time.Date(adjustedDate.Year(), adjustedDate.Month(), adjustedDate.Day(), 0, 0, 0, 0, time.UTC)
		days := int(today.Sub(createdDay) / (24 * time.Hour))

		switch {
		case days == 1:
			return "Yesterday"
		case days < 7:
			return fmt.Sprintf("%dd", days)
		case days < 14:
			return "1w"
		case days < 28:
			return fmt.Sprintf("%dw", days/7)
		case adjustedDate.Year() != now.Year():
			return adjustedDate.Format("Jan 2, 2006")
		default:
			return adjustedDate.Format("Jan 2")
		}
	},
	"currentYear": func() int {
		return time.Now().Year()
	},
	"isAdminToRole": func(isAdmin bool) string {
		if isAdmin == true {
			return "Admin"
		} else {
			return "Member"
		}
	},
	"convertBlankField": func(field string) string {
		if field == "" {
			return "-"
		}
		return field
	},
	"songDetailValue": func(value string) string {
		switch strings.TrimSpace(value) {
		case "", "-", "–", "—":
			return ""
		default:
			return value
		}
	},
	"setlistItemsToTime": func(items []models.SetlistItem) string {
		total := 0

		for _, item := range items {
			if item.Song != nil {
				total += item.Song.LengthSeconds + item.PauseAfterSeconds

			} else if item.Transition != nil {
				total += item.Transition.LengthSeconds + item.PauseAfterSeconds
			} else if item.Break != nil {
				total += item.Break.LengthSeconds + item.PauseAfterSeconds
			}
		}
		minutes := total / 60
		seconds := total % 60

		return fmt.Sprintf("%d:%02d", minutes, seconds)
	},
	"setlistSongsToTime": func(items []models.SetlistItem) string {
		total := 0

		for _, item := range items {
			if item.Song != nil {
				total += item.Song.LengthSeconds + item.PauseAfterSeconds
			}
		}
		minutes := total / 60
		seconds := total % 60

		return fmt.Sprintf("%d:%02d", minutes, seconds)
	},
	"setlistTransitionsToTime": func(items []models.SetlistItem) string {
		total := 0

		for _, item := range items {
			if item.Transition != nil {
				total += item.Transition.LengthSeconds + item.PauseAfterSeconds
			}
		}
		minutes := total / 60
		seconds := total % 60

		return fmt.Sprintf("%d:%02d", minutes, seconds)
	},
	"setlistBreaksToTime": func(items []models.SetlistItem) string {
		total := 0

		for _, item := range items {
			if item.Break != nil {
				total += item.Break.LengthSeconds + item.PauseAfterSeconds
			}
		}
		minutes := total / 60
		seconds := total % 60

		return fmt.Sprintf("%d:%02d", minutes, seconds)
	},

	"setlistPauseTime": func(items []models.SetlistItem) string {
		total := 0
		for _, item := range items {
			total += item.PauseAfterSeconds
		}
		return fmt.Sprintf("%d:%02d", total/60, total%60)
	},

	"lengthSongs": func(songs []models.SongSummary) int {
		return len(songs)
	},
	"lengthSetlistItems": func(songs []models.SetlistItem) int {
		return len(songs)
	},
	"setlistLength": func(setlist []models.SetlistItem) string {
		return strconv.Itoa(len(setlist))
	},
	"setlistSongCount": func(setlist []models.SetlistItem) string {
		count := 0
		for _, item := range setlist {
			if item.ItemType == "song" {
				count++
			}
		}
		return fmt.Sprintf("%v", count)
	},
	"setlistTransitionCount": func(setlist []models.SetlistItem) string {
		count := 0
		for _, item := range setlist {
			if item.ItemType == "transition" {
				count++
			}
		}
		return fmt.Sprintf("%v", count)
	},
	"setlistBreakCount": func(setlist []models.SetlistItem) string {
		count := 0
		for _, item := range setlist {
			if item.ItemType == "break" {
				count++
			}
		}
		return fmt.Sprintf("%v", count)
	},
	"trimSpaceText": func(text string) string {
		return strings.TrimSpace(text)
	},
	"totalItemTime": func(songLength int, pauseLength int) string {
		total := songLength + pauseLength
		minutes := total / 60
		seconds := total % 60

		return fmt.Sprintf("%v:%02d", minutes, seconds)
	},
	"capitalizeItemType": func(item models.SetlistItemType) string {
		s := string(item)
		return strings.ToUpper(s[:1]) + s[1:]
	},
	"countChats": func(chats []models.ChatPreview) string {
		c := len(chats)
		return fmt.Sprintf("%d", c)
	},
	"timeToMonth": func(eventTime time.Time) string {
		month := eventTime.Format("Jan")
		return fmt.Sprintf("%v", month)
	},
	"timeToDay": func(eventTime time.Time) string {
		date := eventTime.Format("02")
		return fmt.Sprintf("%v", date)
	},
	"timeToWeekDay": func(eventTime time.Time) string {
		day := eventTime.Format("Mon")
		return fmt.Sprintf("%v", day)
	},
	"timeToYear": func(value time.Time) string {
		return value.Format("2006")
	},
	"eventStartTime": func(startTime *time.Time, timeZone string) string {
		if startTime == nil {
			return ""
		}
		location, err := time.LoadLocation(timeZone)
		if err != nil {
			return startTime.Format("3:04 PM")
		}
		return startTime.In(location).Format("3:04 PM")
	},
	"timeToWeekDayMDY": func(eventTime time.Time) string {
		return eventTime.Format("Mon, Jan 02, 2006")

	},
	"eventStartEndTime": func(startTime, endTime *time.Time, timeZone string) string {
		if startTime == nil || endTime == nil {
			return ""
		}
		location, err := time.LoadLocation(timeZone)
		if err != nil {
			return fmt.Sprintf("%s - %s", startTime.Format("3:04 PM"), endTime.Format("3:04 PM"))
		}
		return fmt.Sprintf("%s - %s", startTime.In(location).Format("3:04 PM"), endTime.In(location).Format("3:04 PM"))
	},
	"eventEndTime": func(endTime *time.Time, timeZone string) string {
		if endTime == nil {
			return ""
		}
		location, err := time.LoadLocation(timeZone)
		if err != nil {
			return endTime.Format("3:04 PM")
		}
		return endTime.In(location).Format("3:04 PM")
	},
	"eventDateRange":  eventDateRange,
	"homeEventDate":   homeEventDate,
	"homeTaskOverdue": homeTaskOverdue,
	"eventEndDateLabel": func(startDate time.Time, endDate *time.Time) string {
		if endDate == nil || startDate.Format("2006-01-02") == endDate.Format("2006-01-02") {
			return ""
		}
		return "Through " + endDate.Format("Jan 2, 2006")
	},
	"eventHeaderDate": func(eventDate time.Time) string {
		date := eventDate.Format("Jan 2, 2006")
		return fmt.Sprintf("%v", date)
	},
	"notificationDueTime": func(notifDate time.Time, timeZone string) string {
		location, err := time.LoadLocation(timeZone)
		if err != nil {
			location = time.UTC
		}
		return notifDate.In(location).Format("Jan 2")
	},
	"formatTimeInput": func(value *time.Time, timeZone string, layouts ...string) string {

		if value == nil || value.IsZero() {
			return ""
		}
		layout := "3:04 PM"
		if len(layouts) > 0 {
			layout = layouts[0]
		}
		location, err := time.LoadLocation(timeZone)
		if err != nil {
			return value.Format(layout)
		}

		return value.In(location).Format(layout)
	},
	"formatTimeValue": func(value *time.Time, timeZone string) string {
		if value == nil || value.IsZero() {
			return ""
		}
		location, err := time.LoadLocation(timeZone)
		if err != nil {
			return value.Format("15:04")
		}

		return value.In(location).Format("15:04")
	},
	"formatEventLocation": func(city, state string) string {
		return fmt.Sprintf("%v, %v", city, state)
	},
	"formatEventAges": func(ages models.EventAges) string {
		switch ages {
		case models.EventAllAges:
			return "All Ages"
		case models.Event18Plus:
			return "18+"
		case models.Event21Plus:
			return "21+"
		default:
			return "N/A"
		}
	},
	"notificationsCount": func(notifs []models.Notification) int {
		count := 0
		for _, notif := range notifs {
			if notif.ReadAt == nil {
				count++
			}
		}
		return count
	},
	"songInSetlist": func(songID string, songIDs []string) bool {
		return slices.Contains(songIDs, songID)
	},
	"dict": func(pairs ...interface{}) (map[string]interface{}, error) {
		if len(pairs)%2 != 0 {
			return nil, fmt.Errorf("dict requires an even number of arguments")
		}
		dict := make(map[string]interface{}, len(pairs)/2)
		for i := 0; i < len(pairs); i += 2 {
			key, ok := pairs[i].(string)
			if !ok {
				return nil, fmt.Errorf("dict keys must be strings")
			}
			dict[key] = pairs[i+1]
		}
		return dict, nil
	},
	"formatNotificationType": formatNotificationType,
}

func eventDateRange(startDate time.Time, endDate *time.Time) string {
	if endDate == nil || startDate.Format(time.DateOnly) == endDate.Format(time.DateOnly) {
		return startDate.Format("Jan 2, 2006")
	}
	if startDate.Year() == endDate.Year() {
		return fmt.Sprintf("%s - %s", startDate.Format("Jan 2"), endDate.Format("Jan 2, 2006"))
	}
	return fmt.Sprintf("%s - %s", startDate.Format("Jan 2, 2006"), endDate.Format("Jan 2, 2006"))
}

func homeEventDate(event models.Event, userTimezone string) string {
	date := event.EventDate.Format(time.DateOnly)
	if event.EndDate != nil && date != event.EndDate.Format(time.DateOnly) {
		return eventDateRange(event.EventDate, event.EndDate)
	}

	timezone := event.Timezone
	if timezone == "" {
		timezone = userTimezone
	}
	now := time.Now().In(homeDateLocation(timezone))
	switch date {
	case now.Format(time.DateOnly):
		return "Today, " + event.EventDate.Format("Jan 2")
	case now.AddDate(0, 0, 1).Format(time.DateOnly):
		return "Tomorrow, " + event.EventDate.Format("Jan 2")
	default:
		return eventDateRange(event.EventDate, event.EndDate)
	}
}

func homeTaskOverdue(item models.ToDoItem, userTimezone, bandTimezone string) bool {
	if item.DueDate == nil {
		return false
	}

	timezone := userTimezone
	if item.BandID != "" {
		timezone = bandTimezone
	}
	if item.DueTimezone != nil && *item.DueTimezone != "" {
		timezone = *item.DueTimezone
	}
	location := homeDateLocation(timezone)
	year, month, day := item.DueDate.Date()
	deadline := time.Date(year, month, day+1, 0, 0, 0, 0, location)
	if item.DueTime != nil {
		hour, minute, second := item.DueTime.Clock()
		deadline = time.Date(year, month, day, hour, minute, second, item.DueTime.Nanosecond(), location)
	}
	return !time.Now().Before(deadline)
}

func homeDateLocation(timezone string) *time.Location {
	location, err := time.LoadLocation(timezone)
	if err != nil {
		return time.UTC
	}
	return location
}

func Parse() *template.Template {
	tmpl := template.New("").Funcs(funcMap)

	rootFiles, err := filepath.Glob("templates/*.html")
	if err != nil {
		panic(err)
	}
	if len(rootFiles) > 0 {
		template.Must(tmpl.ParseFiles(rootFiles...))
	}

	_, err = tmpl.ParseGlob("templates/partials/*.html")
	if err != nil {
		panic(err)
	}
	template.Must(tmpl.ParseGlob("templates/auth/*.html"))
	template.Must(tmpl.ParseGlob("templates/home/*.html"))
	template.Must(tmpl.ParseGlob("templates/songs/*.html"))
	template.Must(tmpl.ParseGlob("templates/chats/*.html"))
	template.Must(tmpl.ParseGlob("templates/transitions/*.html"))
	template.Must(tmpl.ParseGlob("templates/breaks/*.html"))
	template.Must(tmpl.ParseGlob("templates/events/*.html"))
	template.Must(tmpl.ParseGlob("templates/calendar/*.html"))
	template.Must(tmpl.ParseGlob("templates/goals/*.html"))
	template.Must(tmpl.ParseGlob("templates/files/*.html"))
	template.Must(tmpl.ParseGlob("templates/todo/*.html"))
	template.Must(tmpl.ParseGlob("templates/checklists/*.html"))
	template.Must(tmpl.ParseGlob("templates/bands/*.html"))

	_, err = tmpl.ParseGlob("templates/setlists/*.html")
	if err != nil {
		panic(err)
	}
	_, err = tmpl.ParseGlob("templates/profile/*.html")
	if err != nil {
		panic(err)
	}
	return tmpl
}

var notesURLPattern = regexp.MustCompile(`(?i)\b(?:https?://|www\.)[^\s<>"']+`)

func LinkifyNotes(text string) template.HTML {

	var result strings.Builder
	last := 0

	for _, match := range notesURLPattern.FindAllStringIndex(text, -1) {

		result.WriteString(html.EscapeString(text[last:match[0]]))

		label := strings.TrimRight(text[match[0]:match[1]], ".,;:!?")

		for _, pair := range [][2]string{{"(", ")"}, {"[", "]"}, {"{", "}"}} {
			for strings.HasSuffix(label, pair[1]) && strings.Count(label, pair[1]) > strings.Count(label, pair[0]) {
				label = strings.TrimSuffix(label, pair[1])
			}
		}

		href := label
		if strings.HasPrefix(strings.ToLower(href), "www.") {
			href = "https://" + href
		}

		parsed, err := url.Parse(href)
		if err == nil && parsed.Hostname() != "" && (strings.EqualFold(parsed.Scheme, "http") || strings.EqualFold(parsed.Scheme, "https")) {
			result.WriteString(`<a href="` + html.EscapeString(href) + `" target="_blank" rel="noopener noreferrer">` + html.EscapeString(label) + `</a>`)
		} else {
			result.WriteString(html.EscapeString(label))
		}

		result.WriteString(html.EscapeString(text[match[0]+len(label) : match[1]]))
		last = match[1]
	}
	result.WriteString(html.EscapeString(text[last:]))

	return template.HTML(result.String())
}

func formatNotificationType(notifType models.NotificationType) string {
	switch notifType {
	case models.NotificationChatMention:
		return string(models.NotifBodyChatMention)
	case models.NotificationChatCreated:
		return string(models.NotifBodyChatCreated)

	case models.NotificationSongCreated:
		return string(models.NotifBodySongCreated)
	case models.NotificationSongImported:
		return string(models.NotifBodySongImported)

	case models.NotificationSetlistCreated:
		return string(models.NotifBodySetlistCreated)
	case models.NotificationSetlistUpdated:
		return string(models.NotifBodySetlistUpdated)
	case models.NotificationSetlistDeleted:
		return string(models.NotifBodySetlistDeleted)

	case models.NotificationTaskCreated:
		return string(models.NotifBodyTaskCreated)
	case models.NotificationTaskAssigned:
		return string(models.NotifBodyTaskAssigned)
	case models.NotificationTaskUpdated:
		return string(models.NotifBodyTaskUpdated)
	case models.NotificationTaskDeleted:
		return string(models.NotifBodyTaskDeleted)

	case models.NotificationTodoListCreated:
		return string(models.NotifBodyTodoListCreated)
	case models.NotificationTodoListAssigned:
		return string(models.NotifBodyTodoListAssigned)
	case models.NotificationTodoListUpdated:
		return string(models.NotifBodyTodoListUpdated)
	case models.NotificationTodoListDeleted:
		return string(models.NotifBodyTodoListDeleted)

	case models.NotificationChecklistCreated:
		return string(models.NotifBodyChecklistCreated)
	case models.NotificationChecklistAssigned:
		return string(models.NotifBodyChecklistAssigned)
	case models.NotificationChecklistUpdated:
		return string(models.NotifBodyChecklistUpdated)
	case models.NotificationChecklistDeleted:
		return string(models.NotifBodyChecklistDeleted)

	case models.NotificationEventCreated:
		return string(models.NotifBodyEventCreated)
	case models.NotificationEventUpdated:
		return string(models.NotifBodyEventUpdated)
	case models.NotificationEventCancelled:
		return string(models.NotifBodyEventCancelled)
	case models.NotificationEventMemberInvite:
		return string(models.NotifBodyEventMemberInvite)
	case models.NotificationEventAllConfirmed:
		return string(models.NotifBodyEventAllConfirmed)
	case models.NotificationEventReminder:
		return string(models.NotifBodyEventReminder)

	case models.NotificationNewMember:
		return string(models.NotifBodyNewMember)
	default:
		return ""
	}
}
