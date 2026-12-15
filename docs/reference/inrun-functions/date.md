# Date

Reason about calendar dates (YYYY-MM-DD): parsing and formatting, date comparisons, calendar arithmetic, date windows, weekdays and quarters.

## Reference

| Function | Description |
|----------|-------------|
| [`dateAdd`](#dateadd) | Adds a number of calendar days to a date and returns YYYY-MM-DD. |
| [`dateAfter`](#dateafter) | Returns true when a is after b. |
| [`dateBefore`](#datebefore) | Returns true when a is before b. |
| [`dateBetween`](#datebetween) | Returns true when date is within the date window [start, end). |
| [`dateDayOfMonth`](#datedayofmonth) | Returns the day number within the month. |
| [`dateDayOfWeek`](#datedayofweek) | Returns the weekday name for a date. |
| [`dateDaysSince`](#datedayssince) | Returns the number of calendar days since a date. |
| [`dateDaysUntil`](#datedaysuntil) | Returns the number of calendar days until a date. |
| [`dateDiff`](#datediff) | Returns the signed number of calendar days from a to b. |
| [`dateEqual`](#dateequal) | Returns true when two dates are the same. |
| [`dateFormat`](#dateformat) | Reformats a date using a Go time format layout. |
| [`dateFuture`](#datefuture) | Returns true when the date is after today in UTC. |
| [`dateInWindow`](#dateinwindow) | Returns true when today in UTC is within the date window [start, end). |
| [`dateNotInWindow`](#datenotinwindow) | Returns true when today in UTC is outside the date window [start, end). |
| [`dateNow`](#datenow) | Returns today's date in UTC as YYYY-MM-DD. |
| [`dateOverlaps`](#dateoverlaps) | Returns true when two date windows overlap. |
| [`datePast`](#datepast) | Returns true when the date is before today in UTC. |
| [`dateQuarter`](#datequarter) | Returns the calendar quarter (1–4). |
| [`dateToday`](#datetoday) | Returns true when the date is today in UTC. |
| [`dateValid`](#datevalid) | Returns true when the string is a valid YYYY-MM-DD date. |
| [`dateWeekday`](#dateweekday) | Returns true when the date is Monday through Friday. |
| [`dateWeekend`](#dateweekend) | Returns true when the date is Saturday or Sunday. |

## Functions

### dateAdd

`dateAdd` adds a number of calendar days to a date and returns YYYY-MM-DD. Returns an error when the date is invalid.

```text
{{ dateAdd "2026-12-19" 7 }}   → "2026-12-26"
{{ dateAdd "2026-12-19" -7 }}  → "2026-12-12"
```

### dateAfter

`dateAfter` returns true when a is after b.

```text
{{ dateAfter "2026-02-01" "2026-01-01" }}  → true
```

### dateBefore

`dateBefore` returns true when a is before b.

```text
{{ dateBefore "2026-01-01" "2026-02-01" }}  → true
```

### dateBetween

`dateBetween` returns true when date is within the date window [start, end). The start is inclusive and the end is exclusive.

```text
{{ dateBetween .deploymentDate "2026-12-01" "2027-01-01" }}
```

### dateDayOfMonth

`dateDayOfMonth` returns the day number within the month. Returns 0 for an invalid date.

```text
{{ dateDayOfMonth "2026-12-19" }}  → 19
```

### dateDayOfWeek

`dateDayOfWeek` returns the weekday name for a date. Returns "" for an invalid date.

```text
{{ dateDayOfWeek "2026-12-19" }}  → "Saturday"
```

### dateDaysSince

`dateDaysSince` returns the number of calendar days since a date. Negative when the date is in the future; 0 for today.

```text
{{ dateDaysSince "2026-12-12" }}  → 7
```

### dateDaysUntil

`dateDaysUntil` returns the number of calendar days until a date. Negative when the date is in the past; 0 for today.

```text
{{ dateDaysUntil "2026-12-26" }}  → 7
```

### dateDiff

`dateDiff` returns the signed number of calendar days from a to b. Returns an error when either date is invalid.

```text
{{ dateDiff "2026-12-19" "2026-12-26" }}  → 7
{{ dateDiff "2026-12-26" "2026-12-19" }}  → -7
```

### dateEqual

`dateEqual` returns true when two dates are the same.

```text
{{ dateEqual "2026-01-01" "2026-01-01" }}  → true
```

### dateFormat

`dateFormat` reformats a date using a Go time format layout. Returns "" for an invalid date.

```text
{{ dateFormat "2026-04-13" "Jan 2, 2006" }}  → "Apr 13, 2026"
```

### dateFuture

`dateFuture` returns true when the date is after today in UTC.

```text
{{ dateFuture .maintenance.date }}
```

### dateInWindow

`dateInWindow` returns true when today in UTC is within the date window [start, end). The start is inclusive and the end is exclusive. Returns false when either date is invalid.

```text
{{ dateInWindow "2026-12-01" "2027-01-01" }}
```

### dateNotInWindow

`dateNotInWindow` returns true when today in UTC is outside the date window [start, end). Returns false when either date is invalid.

```text
{{ dateNotInWindow "2026-12-20" "2027-01-05" }}
```

### dateNow

`dateNow` returns today's date in UTC as YYYY-MM-DD.

```text
{{ dateNow }}  → "2026-12-19"
```

### dateOverlaps

`dateOverlaps` returns true when two date windows overlap. Both windows use inclusive starts and exclusive ends.

```text
{{ dateOverlaps "2026-12-01" "2027-01-01" "2026-12-20" "2027-01-20" }}
```

### datePast

`datePast` returns true when the date is before today in UTC.

```text
{{ datePast .certificate.expiryDate }}
```

### dateQuarter

`dateQuarter` returns the calendar quarter (1–4). Returns 0 for an invalid date.

```text
{{ dateQuarter "2026-12-19" }}  → 4
```

### dateToday

`dateToday` returns true when the date is today in UTC.

```text
{{ dateToday .metadata.creationDate }}
```

### dateValid

`dateValid` returns true when the string is a valid YYYY-MM-DD date.

```text
{{ dateValid "2026-12-19" }}  → true
{{ dateValid "2026-02-30" }}  → false
```

### dateWeekday

`dateWeekday` returns true when the date is Monday through Friday.

```text
{{ dateWeekday "2026-12-21" }}  → true
```

### dateWeekend

`dateWeekend` returns true when the date is Saturday or Sunday.

```text
{{ dateWeekend "2026-12-19" }}  → true
```
