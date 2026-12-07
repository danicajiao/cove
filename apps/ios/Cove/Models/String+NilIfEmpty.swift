//
//  String+NilIfEmpty.swift
//  Cove
//

extension String {
    /// `nil` when the string is empty, so optional chains can drop empty labels.
    var nilIfEmpty: String? {
        isEmpty ? nil : self
    }
}
