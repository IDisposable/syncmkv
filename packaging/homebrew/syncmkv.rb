# Template for the formula in IDisposable/homebrew-tap. "make formula" fills in the @...@ values.
class Syncmkv < Formula
  desc "Set the Matroska segment title of MKV files from tags or file names"
  homepage "https://github.com/IDisposable/syncmkv"
  version "@VERSION@"
  license "MIT"

  on_macos do
    on_arm do
      url "https://github.com/IDisposable/syncmkv/releases/download/@TAG@/syncmkv_@TAG@_darwin_arm64.tar.gz"
      sha256 "@SHA_darwin_arm64@"
    end
    on_intel do
      url "https://github.com/IDisposable/syncmkv/releases/download/@TAG@/syncmkv_@TAG@_darwin_amd64.tar.gz"
      sha256 "@SHA_darwin_amd64@"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/IDisposable/syncmkv/releases/download/@TAG@/syncmkv_@TAG@_linux_arm64.tar.gz"
      sha256 "@SHA_linux_arm64@"
    end
    on_intel do
      url "https://github.com/IDisposable/syncmkv/releases/download/@TAG@/syncmkv_@TAG@_linux_amd64.tar.gz"
      sha256 "@SHA_linux_amd64@"
    end
  end

  def install
    bin.install "syncmkv"
  end

  test do
    assert_match "syncmkv v#{version}", shell_output("#{bin}/syncmkv -version")
  end
end
