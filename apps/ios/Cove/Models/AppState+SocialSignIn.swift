//
//  AppState+SocialSignIn.swift
//  Cove
//

import AuthenticationServices
import CryptoKit
import FBSDKLoginKit
import FirebaseAuth
import GoogleSignIn
import SwiftUI

/// Apple, Google and Facebook sign-in. Each hands its Firebase credential to
/// `signInOrLink(with:method:onFailure:)`, which links it to a guest's account
/// instead of signing in when the current user is a guest.
extension AppState {
    // MARK: - Apple

    /// Shows Apple's sign-in sheet. Cancelling it does nothing; any other
    /// failure goes to `onFailure`. Apple sends the name and email only the
    /// first time someone authorizes Cove, so nothing here relies on them.
    func appleLogIn(onFailure: @escaping (Error) -> Void) {
        authMethod = .apple

        let nonce = AppleSignInNonce.random()
        let request = ASAuthorizationAppleIDProvider().createRequest()
        request.requestedScopes = [.fullName, .email]
        request.nonce = AppleSignInNonce.sha256(nonce)

        AppleSignInCoordinator.start(request) { result in
            switch result {
            case let .success(appleID):
                guard
                    let tokenData = appleID.identityToken,
                    let idToken = String(data: tokenData, encoding: .utf8)
                else {
                    self.authMethod = nil
                    onFailure(AppleSignInError.missingIdentityToken)
                    return
                }
                let credential = OAuthProvider.appleCredential(
                    withIDToken: idToken,
                    rawNonce: nonce,
                    fullName: appleID.fullName
                )
                self.signInOrLink(with: credential, method: .apple) { error in
                    self.authMethod = nil
                    print("❌ Firebase Auth Error: \(error.localizedDescription)")
                    onFailure(error)
                }
            case let .failure(error):
                self.authMethod = nil
                print("❌ Apple Sign In Error: \(error.localizedDescription)")
                // `.canceled`: the sheet was closed. `.unknown`: closing the system's
                // "Sign in to your Apple Account" prompt, which already said what to do.
                switch (error as? ASAuthorizationError)?.code {
                case .canceled, .unknown: return
                default: onFailure(AppleSignInError.failed)
                }
            }
        }
    }

    // MARK: - Facebook

    func facebookLogIn(onFailure: @escaping (Error) -> Void) {
        authMethod = .facebook

        let loginManager = LoginManager()

        if AccessToken.current != nil {
            // Access token available -- user already logged in. Perform log out.
            loginManager.logOut()
        } else {
            guard let windowScene = UIApplication.shared.connectedScenes.first as? UIWindowScene else { return }
            guard let rootViewController = windowScene.windows.first?.rootViewController else { return }

            loginManager.logIn(permissions: ["email"], from: rootViewController) { result, error in
                guard error == nil else {
                    self.authMethod = nil
                    print(error?.localizedDescription ?? "Unknown error")
                    return
                }

                guard let result, !result.isCancelled else {
                    self.authMethod = nil
                    print("User cancelled login")
                    return
                }

                var user: Profile?
                var error: Error?

                Profile.loadCurrentProfile { profile, fbError in
                    user = profile
                    error = fbError
                }

                self.authenticateUser(for: user, with: error) { error in
                    onFailure(error)
                }
            }
        }
    }

    // MARK: - Google

    func googleLogIn(onFailure: @escaping (Error) -> Void) {
        authMethod = .google

        if GIDSignIn.sharedInstance.hasPreviousSignIn() {
            GIDSignIn.sharedInstance.restorePreviousSignIn { [unowned self] user, error in
                // If restore fails, fall back to fresh sign-in
                if error != nil {
                    print("⚠️ Failed to restore previous sign-in, attempting fresh sign-in...")
                    GIDSignIn.sharedInstance.signOut()
                    performFreshGoogleSignIn(onFailure: onFailure)
                } else {
                    authenticateUser(for: user, with: error) { error in
                        onFailure(error)
                    }
                }
            }
        } else {
            performFreshGoogleSignIn(onFailure: onFailure)
        }
    }

    private func performFreshGoogleSignIn(onFailure: @escaping (Error) -> Void) {
        guard let windowScene = UIApplication.shared.connectedScenes.first as? UIWindowScene else { return }
        guard let rootViewController = windowScene.windows.first?.rootViewController else { return }

        GIDSignIn.sharedInstance.signIn(withPresenting: rootViewController) { signInResult, error in
            guard let result = signInResult else {
                self.authMethod = nil
                if let error {
                    print("❌ Google Sign In Error:")
                    print("Description: \(error.localizedDescription)")
                    let nsError = error as NSError
                    print("Domain: \(nsError.domain)")
                    print("Code: \(nsError.code)")
                    print("UserInfo: \(nsError.userInfo)")
                    if let underlyingError = nsError.userInfo[NSUnderlyingErrorKey] as? NSError {
                        print("Underlying Error: \(underlyingError)")
                    }
                }
                return
            }
            self.authenticateUser(for: result.user, with: error) { error in
                onFailure(error)
            }
        }
    }

    /// Authenticate Google user with Firebase
    private func authenticateUser(for user: GIDGoogleUser?, with error: Error?, onFailure: @escaping (Error) -> Void) {
        if let error {
            authMethod = nil
            print("❌ Google Auth Error (before Firebase):")
            print("Description: \(error.localizedDescription)")
            let nsError = error as NSError
            print("Domain: \(nsError.domain)")
            print("Code: \(nsError.code)")
            print("UserInfo: \(nsError.userInfo)")
            return
        }

        guard
            let accessToken = user?.accessToken.tokenString,
            let idToken = user?.idToken?.tokenString
        else { return }

        let credential = GoogleAuthProvider.credential(withIDToken: idToken, accessToken: accessToken)

        signInOrLink(with: credential, method: .google) { error in
            GIDSignIn.sharedInstance.signOut()
            self.authMethod = nil
            print("❌ Firebase Auth Error: \(error.localizedDescription)")
            onFailure(error)
        }
    }

    /// Authenticate Facebook user with Firebase
    private func authenticateUser(for user: Profile?, with error: Error?, onFailure: @escaping (Error) -> Void) {
        if let error {
            authMethod = nil
            print(error.localizedDescription)
            return
        }

        guard let tokenString = AccessToken.current?.tokenString else { return }
        let credential = FacebookAuthProvider.credential(withAccessToken: tokenString)

        signInOrLink(with: credential, method: .facebook) { error in
            LoginManager().logOut()
            self.authMethod = nil
            print(error.localizedDescription)
            onFailure(error)
        }
    }
}

// MARK: - Apple helpers

private enum AppleSignInError: LocalizedError {
    case missingIdentityToken
    case failed

    var errorDescription: String? {
        switch self {
        case .missingIdentityToken: "Apple didn't return a sign-in token. Please try again."
        case .failed: "Couldn't sign in with Apple. Please try again."
        }
    }
}

/// The nonce ties Apple's identity token to this sign-in: Apple gets its
/// SHA-256 hash, Firebase gets the raw value and checks they match.
private enum AppleSignInNonce {
    static func random(length: Int = 32) -> String {
        // 64 characters (Firebase's set, without "W"), so `byte % 64` picks each one equally often.
        let charset = Array("0123456789ABCDEFGHIJKLMNOPQRSTUVXYZabcdefghijklmnopqrstuvwxyz-._")
        var bytes = [UInt8](repeating: 0, count: length)
        let status = SecRandomCopyBytes(kSecRandomDefault, length, &bytes)
        precondition(status == errSecSuccess, "Couldn't generate a nonce: \(status)")
        return String(bytes.map { charset[Int($0) % charset.count] })
    }

    static func sha256(_ input: String) -> String {
        SHA256.hash(data: Data(input.utf8)).map { String(format: "%02x", $0) }.joined()
    }
}

/// Runs one Apple sign-in request. It keeps itself alive until Apple answers,
/// since `ASAuthorizationController` holds its delegate weakly.
private final class AppleSignInCoordinator: NSObject, ASAuthorizationControllerDelegate,
    ASAuthorizationControllerPresentationContextProviding
{
    private let completion: (Result<ASAuthorizationAppleIDCredential, Error>) -> Void
    private var keepAlive: AppleSignInCoordinator?

    private init(completion: @escaping (Result<ASAuthorizationAppleIDCredential, Error>) -> Void) {
        self.completion = completion
    }

    static func start(
        _ request: ASAuthorizationAppleIDRequest,
        completion: @escaping (Result<ASAuthorizationAppleIDCredential, Error>) -> Void
    ) {
        let coordinator = AppleSignInCoordinator(completion: completion)
        coordinator.keepAlive = coordinator
        let controller = ASAuthorizationController(authorizationRequests: [request])
        controller.delegate = coordinator
        controller.presentationContextProvider = coordinator
        controller.performRequests()
    }

    func presentationAnchor(for _: ASAuthorizationController) -> ASPresentationAnchor {
        let scene = UIApplication.shared.connectedScenes.first { $0.activationState == .foregroundActive } as? UIWindowScene
        return scene?.keyWindow ?? ASPresentationAnchor()
    }

    func authorizationController(controller _: ASAuthorizationController, didCompleteWithAuthorization authorization: ASAuthorization) {
        if let appleID = authorization.credential as? ASAuthorizationAppleIDCredential {
            finish(.success(appleID))
        } else {
            finish(.failure(AppleSignInError.missingIdentityToken))
        }
    }

    func authorizationController(controller _: ASAuthorizationController, didCompleteWithError error: Error) {
        finish(.failure(error))
    }

    private func finish(_ result: Result<ASAuthorizationAppleIDCredential, Error>) {
        completion(result)
        keepAlive = nil
    }
}
