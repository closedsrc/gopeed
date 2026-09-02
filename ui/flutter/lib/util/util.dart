import 'dart:async';
import 'dart:convert';
import 'dart:io';

import 'package:crypto/crypto.dart';
import 'package:flutter/foundation.dart';
import 'package:flutter/services.dart';
import 'package:path_provider/path_provider.dart';
import 'package:path/path.dart' as path;

class Util {
  static String? _storageDir;

  static String cleanPath(String path) {
    path = path.replaceAll(RegExp(r'\\'), "/");
    if (path.startsWith(".")) {
      path = path.substring(1);
    }
    if (path.startsWith("/")) {
      path = path.substring(1);
    }
    return path;
  }

  static String safeDir(String path) {
    if (path == "." || path == "./" || path == ".\\") {
      return "";
    }
    return path;
  }

  static String safePathJoin(List<String> paths) {
    return paths
        .where((e) => e.isNotEmpty)
        .map((e) => safeDir(e))
        .join("/")
        .replaceAll(RegExp(r'//'), "/");
  }

  static String fmtByte(int byte) {
    if (byte < 0) {
      return "0 B";
    } else if (byte < 1024) {
      return "$byte B";
    } else if (byte < 1024 * 1024) {
      return "${(byte / 1024).toStringAsFixed(2)} KB";
    } else if (byte < 1024 * 1024 * 1024) {
      return "${(byte / 1024 / 1024).toStringAsFixed(2)} MB";
    } else {
      return "${(byte / 1024 / 1024 / 1024).toStringAsFixed(2)} GB";
    }
  }

  static Future<void> initStorageDir() async {
    var storageDir = "";
    if (Util.isWindows()) {
      // Prefer <exeDir>\storage (portable), but fall back to a per-user
      // writable location when the exe lives somewhere non-writable such as
      // Program Files (installer). The daemon resolves the same way, and the
      // UI also passes this dir to it explicitly, so they always agree.
      final exeStorage =
          path.join(File(Platform.resolvedExecutable).parent.path, "storage");
      if (await _isDirWritable(exeStorage)) {
        storageDir = exeStorage;
      } else {
        final localAppData = Platform.environment['LOCALAPPDATA'] ??
            (await getApplicationSupportDirectory()).path;
        storageDir = path.join(localAppData, 'Gopeed', 'storage');
        await Directory(storageDir).create(recursive: true);
      }
    } else if (!Util.isWeb()) {
      if (Util.isLinux()) {
        storageDir = File(Platform.resolvedExecutable).parent.path;
        // check has write permission, if not, fallback to application support dir
        try {
          final testFile = File(path.join(storageDir, ".test"));
          await testFile.writeAsString("test");
          await testFile.delete();
        } catch (e) {
          storageDir = (await getApplicationSupportDirectory()).path;
        }
      } else {
        storageDir = (await getApplicationSupportDirectory()).path;
      }
    }
    _storageDir = storageDir;
  }

  static Future<bool> _isDirWritable(String dir) async {
    try {
      await Directory(dir).create(recursive: true);
      final probe = File(path.join(dir, ".write_test"));
      await probe.writeAsString("ok");
      await probe.delete();
      return true;
    } catch (_) {
      return false;
    }
  }

  static String getStorageDir() {
    return _storageDir!;
  }

  static isAndroid() {
    return !kIsWeb && Platform.isAndroid;
  }

  static isIOS() {
    return !kIsWeb && Platform.isIOS;
  }

  static isMobile() {
    return !kIsWeb && (Platform.isAndroid || Platform.isIOS);
  }

  static isDesktop() {
    if (kIsWeb) {
      return false;
    }
    return Platform.isWindows || Platform.isLinux || Platform.isMacOS;
  }

  static isWindows() {
    return !kIsWeb && Platform.isWindows;
  }

  static isMacos() {
    return !kIsWeb && Platform.isMacOS;
  }

  static isLinux() {
    return !kIsWeb && Platform.isLinux;
  }

  static isWeb() {
    return kIsWeb;
  }

  static supportUnixSocket() {
    if (kIsWeb) {
      return false;
    }
    return Platform.isLinux || Platform.isMacOS || Platform.isAndroid;
  }

  static List<String> textToLines(String text) {
    if (text.isEmpty) {
      return [];
    }
    const ls = LineSplitter();
    return ls.convert(text).where((line) => line.isNotEmpty).toList();
  }

  // if one future complete, return the result, only all future error, return the last error
  static anyOk<T>(Iterable<Future<T>> futures) {
    final completer = Completer<T>();
    Object lastError;
    var count = futures.length;
    for (var future in futures) {
      future.then((value) {
        if (!completer.isCompleted) {
          completer.complete(value);
        }
      }).catchError((e) {
        lastError = e;
        count--;
        if (count == 0) {
          completer.completeError(lastError);
        }
      });
    }
    return completer.future;
  }

  static void Function() debounce(Function() fn, int ms) {
    Timer? timer;
    return () {
      timer?.cancel();
      timer = Timer(Duration(milliseconds: ms), fn);
    };
  }

  static Future<String> homePathJoin(String fileName) async {
    if (Util.isWindows()) {
      final execPath = Platform.resolvedExecutable;
      final execDir = path.dirname(execPath);
      return path.join(execDir, fileName);
    }

    final dir = await getApplicationSupportDirectory();
    return path.join(dir.path, fileName);
  }

  static Future<void> installAsset(String assetPath, String targetPath,
      {bool executable = false}) async {
    Future<List<int>> getAssetData() async {
      final asset = await rootBundle.load(assetPath);
      return asset.buffer.asUint8List(asset.offsetInBytes, asset.lengthInBytes);
    }

    // Check if target file is not installed
    if (!await File(targetPath).exists()) {
      final assetData = await getAssetData();
      final file = File(targetPath);
      await file.writeAsBytes(assetData);
      // Add execute permission when file first created
      if (executable && !Platform.isWindows) {
        await Process.run('chmod', ['+x', targetPath]);
      }
      return;
    }

    // Check if target file needs to be updated
    final assetData = await getAssetData();
    if (_md5(assetData) != await _md5File(File(targetPath))) {
      await File(targetPath).writeAsBytes(assetData);
      return;
    }
  }

  static String _md5(List<int> data) {
    return md5.convert(data).toString();
  }

  static Future<String> _md5File(File file) async {
    // Read + convert instead of streaming: when a Hash is used as a stream
    // transformer it emits the digest as a raw byte List, whose toString is
    // "[1, 2, ...]" — never equal to _md5's hex — so installAsset would
    // rewrite identical targets on every boot (and fail when the target exe
    // is running/locked on Windows).
    return _md5(await file.readAsBytes());
  }
}
