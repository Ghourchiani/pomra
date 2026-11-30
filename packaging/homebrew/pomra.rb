# Draft Homebrew formula — DO NOT publish until a GitHub Release exists.
# After v0.1.0 assets are public, fill url/sha256 from the Release page, then:
#   brew install --build-from-source ./packaging/homebrew/pomra.rb
# or push to a tap.
class Pomra < Formula
  desc "Local Evidence→Verdict CLI for payment webhooks"
  homepage "https://ghourchiani.ir"
  version "0.1.0"
  license "Apache-2.0"

  on_macos do
    on_arm do
      url "https://github.com/BTF-Kabir-2020/pomra/releases/download/v0.1.0/pomra-v0.1.0-darwin-arm64"
      sha256 "REPLACE_AFTER_RELEASE"
    end
    on_intel do
      url "https://github.com/BTF-Kabir-2020/pomra/releases/download/v0.1.0/pomra-v0.1.0-darwin-amd64"
      sha256 "REPLACE_AFTER_RELEASE"
    end
  end

  on_linux do
    on_intel do
      url "https://github.com/BTF-Kabir-2020/pomra/releases/download/v0.1.0/pomra-v0.1.0-linux-amd64"
      sha256 "REPLACE_AFTER_RELEASE"
    end
    on_arm do
      url "https://github.com/BTF-Kabir-2020/pomra/releases/download/v0.1.0/pomra-v0.1.0-linux-arm64"
      sha256 "REPLACE_AFTER_RELEASE"
    end
  end

  def install
    bin.install Dir["pomra*"].first => "pomra"
  end

  test do
    assert_match "planned: 0", shell_output("#{bin}/pomra doctor")
  end
end
