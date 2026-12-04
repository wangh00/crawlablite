package pythonenv

import (
	"crawlablite.local/core/entity"
	"errors"
	"os"
	"path/filepath"
	"strings"
)

// SDK upgrades are explicit, offline, SDK-only operations. Ordinary installs
// continue to constrain the existing SDK and never turn into implicit upgrades.
func SDKVersionFromPackages(packages []entity.PythonPackage) string {
	for _, p := range packages {
		name := strings.NewReplacer("_", "-", ".", "-").Replace(strings.ToLower(p.Name))
		if name == "crawlablite-sdk" {
			return p.Version
		}
	}
	return ""
}

func ValidateSDKUpgrade(expected, target string) error {
	if target != SDKVersion {
		return errors.New("只能升级到当前节点随平台提供的兼容SDK版本")
	}
	if _, err := sdkConstraintsForVersion(expected); err != nil {
		return errors.New("当前SDK版本未知，请先刷新库列表检查环境")
	}
	return nil
}

func sdkUpgradeWheel() (string, error) {
	p := filepath.Join("/opt/crawlablite/wheels", "crawlablite_sdk-"+SDKVersion+"-py3-none-any.whl")
	fi, err := os.Lstat(p)
	if err != nil || !fi.Mode().IsRegular() || fi.Size() > 10*1024*1024 {
		return "", errors.New("节点缺少兼容的离线SDK安装包，请升级节点镜像后重试")
	}
	return p, nil
}

// All values are argv, never interpolated Python or shell. Validate the bundled
// wheel and fixed dependencies before pip can replace any installed SDK files.
// Missing SDK metadata is repairable after an interrupted earlier upgrade.
const sdkUpgradePreflight = `import sys, pathlib, zipfile, email.parser, importlib.metadata as m
wheel, expected, target = sys.argv[1:]
assert sys.version_info >= (3, 10), 'SDK requires Python 3.10 or newer'
with zipfile.ZipFile(wheel) as z:
    prefix = 'crawlablite_sdk-' + target + '.dist-info/'
    for entry in z.infolist():
        path = pathlib.PurePosixPath(entry.filename)
        assert not path.is_absolute() and '..' not in path.parts and '\\' not in entry.filename, 'Unsafe SDK wheel path'
        assert path.parts and path.parts[0] in ('crawlablite', prefix[:-1]), 'SDK wheel may only replace SDK files'
        assert (entry.external_attr >> 16) & 0o170000 != 0o120000, 'SDK wheel may not contain symlinks'
    metadata = email.parser.Parser().parsestr(z.read(prefix + 'METADATA').decode())
    assert metadata['Name'] == 'crawlablite-sdk' and metadata['Version'] == target, 'SDK wheel version mismatch'
    assert set(metadata.get_all('Requires-Dist', [])) == {'grpcio==1.84.0', 'protobuf==7.36.2'}, 'Unexpected SDK dependencies'
    assert 'Root-Is-Purelib: true' in z.read(prefix + 'WHEEL').decode(), 'SDK wheel must be pure Python'
for name, version in (('grpcio', '1.84.0'), ('protobuf', '7.36.2')):
    assert m.version(name) == version, 'SDK dependency mismatch: ' + name + ' must be ' + version
try:
    current = m.version('crawlablite-sdk')
except m.PackageNotFoundError:
    current = ''
assert current in (expected, target, ''), 'SDK version changed; refresh inventory before upgrading'
print('SDK: ' + (current or '(missing; repair)') + ' -> ' + target, flush=True)
print('Offline SDK-only upgrade; other packages, environment ID and crawler bindings are preserved.', flush=True)
`
