import 'dart:async';
import 'dart:convert';
import 'dart:ffi';
import 'dart:io';

import '../../util/util.dart';
import '../common/libgopeed_channel.dart';
import '../common/libgopeed_ffi.dart';
import '../common/libgopeed_interface.dart';
import '../common/start_config.dart';
import '../ffi/libgopeed_bind.dart';
import '../libgopeed_boot.dart';

LibgopeedBoot create() => LibgopeedBootNative();

class LibgopeedBootNative implements LibgopeedBoot {
  LibgopeedInterface? _libgopeed;
  Process? _daemon;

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

    final daemonPath = '${File(Platform.resolvedExecutable).parent.path}\\gopeed-daemon.exe';
    final infoFile = File('${Util.getStorageDir()}\\daemon.json');
    if (!infoFile.existsSync()) {
      _daemon = await Process.start(daemonPath, const ['--hidden'], mode: ProcessStartMode.detached);
      for (var i = 0; i < 50 && !infoFile.existsSync(); i++) {
        await Future<void>.delayed(const Duration(milliseconds: 100));
      }
    }
    if (!infoFile.existsSync()) {
      throw StateError('Gopeed daemon did not start: $daemonPath');
    }
    final info = jsonDecode(await infoFile.readAsString()) as Map<String, dynamic>;
    final port = info['port'] as int;
    cfg.network = 'tcp';
    cfg.address = '127.0.0.1:$port';
    cfg.apiToken = info['apiToken'] as String? ?? '';
    return port;
  }

  @override
  Future<void> stop() async {
    if (Platform.isWindows) {
      // Closing the UI must not stop the daemon; its tray owns the lifetime.
      return;
    }
    await _libgopeed?.stop();
    _daemon?.kill();
  }
}
