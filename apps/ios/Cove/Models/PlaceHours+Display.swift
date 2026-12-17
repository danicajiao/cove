//
//  PlaceHours+Display.swift
//  Cove
//

import Foundation

extension Components.Schemas.PlaceHours {
    /// One line for the Hours row in More details: the days that share hours,
    /// then the hours, then the season. Closed days are left out.
    ///
    /// - "Open daily · 7 AM – 6 PM"
    /// - "Mon–Sat · 6 AM – 6 PM"
    /// - "Mon–Fri · 6:30 AM – 6 PM, Sat–Sun · 7 AM – 6 PM"
    /// - "Thu–Tue · 10 AM – 7 PM, Wed · 10 AM – 6 PM"
    /// - "Sun · 9 AM – 1 PM · May to November"
    ///
    /// `nil` when there are no openings.
    var displayText: String? {
        let byDay = Self.days.map { day in
            weekly.filter { $0.day == day }.map { "\(Self.time($0.opens)) – \(Self.time($0.closes))" }
                .joined(separator: ", ").nilIfEmpty
        }
        guard byDay.contains(where: { $0 != nil }) else { return nil }

        var text: String = if let hours = byDay[0], byDay.allSatisfy({ $0 == hours }) {
            "Open daily · \(hours)"
        } else {
            Self.runs(byDay)
                .sorted { ($0.count, -$0.start) > ($1.count, -$1.start) }
                .map { "\($0.label) · \($0.hours)" }
                .joined(separator: ", ")
        }
        if let season, let first = Self.month(season.from_month), let last = Self.month(season.to_month) {
            text += " · \(first) to \(last)"
        }
        return text
    }

    private static let days: [Components.Schemas.Opening.dayPayload] = [.mon, .tue, .wed, .thu, .fri, .sat, .sun]
    private static let dayNames = ["Mon", "Tue", "Wed", "Thu", "Fri", "Sat", "Sun"]

    /// Days in a row with the same hours. A run can wrap from Sunday to
    /// Monday ("Thu–Tue").
    private struct Run {
        let start: Int
        let count: Int
        let hours: String

        var label: String {
            count == 1 ? dayNames[start] : "\(dayNames[start])–\(dayNames[(start + count - 1) % 7])"
        }
    }

    /// Splits the week into runs of open days with the same hours, starting
    /// where the hours change so a run that wraps the week stays whole.
    private static func runs(_ byDay: [String?]) -> [Run] {
        let start = (0 ..< 7).first { byDay[$0] != byDay[($0 + 6) % 7] } ?? 0
        var runs: [Run] = []
        var index = 0
        while index < 7 {
            let day = (start + index) % 7
            var count = 1
            while index + count < 7, byDay[(start + index + count) % 7] == byDay[day] {
                count += 1
            }
            if let hours = byDay[day] {
                runs.append(Run(start: day, count: count, hours: hours))
            }
            index += count
        }
        return runs
    }

    /// "09:00" → "9 AM", "06:30" → "6:30 AM", "12:00" → "12 PM", "00:00" → "12 AM".
    private static func time(_ hhmm: String) -> String {
        let parts = hhmm.split(separator: ":").compactMap { Int($0) }
        guard parts.count == 2 else { return hhmm }
        let hour = parts[0] % 12 == 0 ? 12 : parts[0] % 12
        let suffix = parts[0] < 12 ? "AM" : "PM"
        return parts[1] == 0 ? "\(hour) \(suffix)" : String(format: "%d:%02d %@", hour, parts[1], suffix)
    }

    /// The month's full name, e.g. 5 → "May".
    private static func month(_ number: Int) -> String? {
        let names = Calendar.current.standaloneMonthSymbols
        return (1 ... names.count).contains(number) ? names[number - 1] : nil
    }
}
