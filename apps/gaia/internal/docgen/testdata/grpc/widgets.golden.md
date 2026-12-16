---
title: "Widgets"
description: "Widgets manages widgets <safely> & in bulk."
---

# Widgets

Widgets manages widgets \<safely\> \& in bulk.

A second paragraph mentions \`code\`, a \| pipe, a \{brace\} and a \[bracket\] so the renderer has to escape every one of them.

Package: `fixture`

Source: `proto/fixture.proto`

## RPCs

| RPC | Request | Response | Description |
| --- | --- | --- | --- |
| `GetWidget` | `GetWidgetRequest` | `Widget` | GetWidget returns one widget by id. |
| `Sync` | `stream Widget` | `stream Widget` | Sync exchanges widget changes in both directions. |
| `Upload` | `stream Widget` | `UploadSummary` | Upload sends a batch of widgets and returns a summary. |
| `WatchWidgets` | `google.protobuf.Empty` | `stream Widget` | WatchWidgets streams every change to the widget set. |

### GetWidget

GetWidget returns one widget by id.

The \<id\> placeholder must name an existing widget. Failures: NOT\_FOUND when it does not exist.

- Request: `GetWidgetRequest`
- Response: `Widget`
- Client streaming: no
- Server streaming: no

### Sync

Sync exchanges widget changes in both directions.

- Request: `Widget`
- Response: `Widget`
- Client streaming: yes
- Server streaming: yes

### Upload

Upload sends a batch of widgets and returns a summary.

- Request: `Widget`
- Response: `UploadSummary`
- Client streaming: yes
- Server streaming: no

### WatchWidgets

WatchWidgets streams every change to the widget set. It never ends on its own.

- Request: `google.protobuf.Empty`
- Response: `Widget`
- Client streaming: no
- Server streaming: yes

## Messages

### GetWidgetRequest

GetWidgetRequest selects one widget.

| Field | Number | Type | Description |
| --- | --- | --- | --- |
| `id` | 1 | `string` | Id of the widget, as returned by Upload. |

### UploadSummary

UploadSummary reports the outcome of an Upload.

| Field | Number | Type | Description |
| --- | --- | --- | --- |
| `count` | 1 | `int64` | Count of widgets stored. |

### Widget

Widget is one widget.

| Field | Number | Type | Description |
| --- | --- | --- | --- |
| `id` | 1 | `string` | Id of the widget. |
| `tags` | 2 | `repeated string` | Tags attached to the widget, in the order they were added. |
| `labels` | 3 | `map<string, string>` | Labels maps a label key to its value; keys with a \| are rejected. |
| `parts` | 4 | `map<string, Widget>` | Parts maps a part name to the part widget. |
| `color` | 5 | `Color` | Paint color of the widget. |
| `created` | 6 | `google.protobuf.Timestamp` | Created is when the widget was made. |
| `detail` | 7 | `Widget.Detail` | Detail is an optional nested description. |
| `nickname` | 8 | `optional string` | Nickname is an optional alias; unset is different from empty. |
| `shelf` | 9 | `string` (oneof `location`) | Shelf the widget is stored on. |
| `bin` | 10 | `int32` (oneof `location`) | Bin the widget is stored in. |

Oneof `location`: Exactly one of the two location fields is set.

### Widget.Detail

Detail holds an optional second-level description.

| Field | Number | Type | Description |
| --- | --- | --- | --- |
| `text` | 1 | `string` | Text of the description. |

## Enums

### Color

Color is the paint color of a widget.

| Value | Number | Description |
| --- | --- | --- |
| `COLOR_UNSPECIFIED` | 0 | COLOR\_UNSPECIFIED means no color was chosen. |
| `COLOR_RED` | 1 | COLOR\_RED is red paint. |
| `COLOR_BLUE` | 2 | COLOR\_BLUE is blue paint, also written as \`blue\` or "b\|b". |
