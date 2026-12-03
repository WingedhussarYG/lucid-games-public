import Flutter
import UIKit

@main
@objc class AppDelegate: FlutterAppDelegate {
  private var languageChannel: FlutterMethodChannel?
  private var pendingLanguage: String?
  private func languageHint(_ url: URL?) -> String? {
    guard let url = url, let parts = URLComponents(url: url, resolvingAgainstBaseURL: false),
          parts.scheme == "lucidpublicgames", parts.host == "language",
          let value = parts.queryItems?.first(where: { $0.name == "lang" })?.value,
          ["ko","en","es","ja","zh","de","fr"].contains(value) else { return nil }
    return value
  }
  override func application(_ app: UIApplication, open url: URL, options: [UIApplication.OpenURLOptionsKey: Any] = [:]) -> Bool {
    if let value = languageHint(url) {
      pendingLanguage = value
      languageChannel?.invokeMethod("language", arguments: value)
      return true
    }
    return super.application(app, open: url, options: options)
  }
  override func application(
    _ application: UIApplication,
    didFinishLaunchingWithOptions launchOptions: [UIApplication.LaunchOptionsKey: Any]?
  ) -> Bool {
    GeneratedPluginRegistrant.register(with: self)
    if let controller = window?.rootViewController as? FlutterViewController {
      pendingLanguage = languageHint(launchOptions?[.url] as? URL)
      languageChannel = FlutterMethodChannel(name: "games.lucidpublic.launcher/language", binaryMessenger: controller.binaryMessenger)
      languageChannel?.setMethodCallHandler { [weak self] call, result in
        switch call.method {
        case "initial": result(self?.pendingLanguage)
        case "downloadLanguage":
          guard let url = Bundle.main.url(forResource: "lucid-download-language", withExtension: "txt"),
                let value = try? String(contentsOf: url, encoding: .utf8) else { result(nil); return }
          result(value.trimmingCharacters(in: .whitespacesAndNewlines))
        default: result(FlutterMethodNotImplemented)
        }
      }
    }
    return super.application(application, didFinishLaunchingWithOptions: launchOptions)
  }
}
