import 'dart:async';
import 'dart:convert';
import 'dart:ffi';
import 'dart:io';

import 'package:path/path.dart' as path;

import '../../util/util.dart';
import '../common/libgopeed_channel.dart';
import '../common/libgopeed_ffi.dart';
import '../common/libgopeed_interface.dart';
import '../common/start_config.dart';
import '../ffi/libgopeed_bind.dart';
import '../libgopeed_boot.dart';

LibgopeedBoot create() => LibgopeedBootNative();

const _daemonExecName = 'gopeed-daemon.exe';
const _daemonInfoFile = 'daemon.json';

class LibgopeedBootNative implements LibgopeedBoot {
  LibgopeedInterface? _libgopeed;

  LibgopeedBootNative() {
    if (Util.isDesktop() && !Platform.isWindows) {
      var libName = "libgopeed.";
      if (Platform.isMacOS) libName += "dylib";
      if (Platform.isLinux) libName += "so";
      _libgopeed = LibgopeedFFi(LibgopeedBind(DynamicLibrary.open(libName)));
    } else if (!Util.isDesktop()) {
      _libgopeed = LibgopeedChannel();
    }
  }

  @override
  Future<int> start(StartConfig cfg) async {
    if (!Platform.isWindows) {
      cfg.storage = 'bolt';
      cfg.storageDir = Util.getStorageDir();
      cfg.refreshInterval = 0;
      return _libgopeed!.start(cfg);
    }

    // Windows: the download engine runs in the resident gopeed-daemon.exe, not
    // in-process. Attach to a running daemon first (autostart keeps one alive
    // across window sessions); only when none is alive do we (re)install the
    // bundled daemon exe into the storage dir and spawn one. The write must
    // never happen while a daemon is up: Windows locks a running exe's image,
    // so the copy would throw a sharing violation and take the whole boot down.
    final storageDir = Util.getStorageDir();
    final daemonPath = path.join(storageDir, _daemonExecName);
    final infoFile = File(path.join(storageDir, _daemonInfoFile));
    var info = await _readAliveDaemon(infoFile);
    if (info == null) {
      await _installDaemonExe(daemonPath);
      if (await infoFile.exists()) {
        try {
          await infoFile.delete();
        } catch (_) {}
      }
      await Process.start(
          daemonPath,
          [
            '--hidden',
            '--storage-dir',
            storageDir,
            '--ui-exe',
            Platform.resolvedExecutable,
          ],
          mode: ProcessStartMode.detached);
      for (var i = 0; i < 100 && info == null; i++) {
        await Future<void>.delayed(const Duration(milliseconds: 100));
        info = await _readAliveDaemon(infoFile);
      }
    }
    if (info == null) {
      throw StateError('Gopeed daemon failed to start: $daemonPath');
    }

    final port = info['port'] as int;
    cfg.network = 'tcp';
    cfg.address = '127.0.0.1:$port';
    cfg.apiToken = info['apiToken'] as String? ?? '';
    return port;
  }

  /// Installs the bundled daemon exe into the storage dir. Only called when no
  /// live daemon is serving; a stale one (spawned at login but never able to
  /// bind, e.g. a boot-time race) can still hold the exe lock, so on a sharing
  /// violation we kill lingering daemon processes and retry once.
  Future<void> _installDaemonExe(String daemonPath) async {
    Future<void> install() => Util.installAsset(
        'assets/exec/$_daemonExecName', daemonPath,
        executable: true);
    try {
      await install();
    } on FileSystemException catch (e) {
      if (e.osError?.errorCode != 32) rethrow;
      await Process.run('taskkill', ['/IM', _daemonExecName, '/F']);
      await Future<void>.delayed(const Duration(milliseconds: 300));
      await install();
    }
  }

  /// Returns the daemon discovery info only if the file exists and the port is
  /// actually accepting connections, so a stale file from a crashed daemon is
  /// never trusted.
  Future<Map<String, dynamic>?> _readAliveDaemon(File infoFile) async {
    if (!await infoFile.exists()) return null;
    Map<String, dynamic> info;
    try {
      info = jsonDecode(await infoFile.readAsString()) as Map<String, dynamic>;
    } catch (_) {
      return null;
    }
    final port = info['port'];
    if (port is! int) return null;
    try {
      final socket = await Socket.connect('127.0.0.1', port,
          timeout: const Duration(milliseconds: 500));
      socket.destroy();
      return info;
    } catch (_) {
      return null;
    }
  }

  @override
  Future<void> stop() async {
    // On Windows the daemon owns its own lifetime (tray "Exit"); closing the
    // UI must not stop downloads, so this is intentionally a no-op there.
    if (Platform.isWindows) return;
    await _libgopeed?.stop();
  }
}
