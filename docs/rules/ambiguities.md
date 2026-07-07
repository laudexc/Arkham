# Rules Ambiguities

Этот файл нужен для фиксации временных трактовок, пока проект опирается только на `Learn to Play`.

## Шаблон записи

- Source:
- Topic:
- Current assumption:
- Tests covering behavior:
- Status:

## Current entries

- Source: Arkham Horror 2nd Edition rulebook, setup flow and turn sequence
- Topic: What the initial persisted session should contain before investigator sheets and component decks are modeled as data
- Current assumption: The domain should store 2nd-edition turn structure and ancient one selection immediately, but investigator-specific starting stats, possessions, and home locations remain unresolved until a content pack provides the sheet data
- Tests covering behavior: `internal/app/session/service_test.go`
- Status: Accepted temporary architecture rule
