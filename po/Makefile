# ==============================================================================
# AuralisOS translations (gettext)
#   make -C po pot                  regenerate po/auralis.pot from the sources
#   make -C po new LANG_CODE=or     start a new language from the template
#   make -C po update               merge new strings into every .po file
#   make -C po mo                   compile .po files into po/build/<lang>/LC_MESSAGES
#   make -C po install DESTDIR=...  install .mo files under $(LOCALEDIR)
# ==============================================================================

DOMAIN    := auralis
LOCALEDIR ?= /usr/share/locale
ROOT      := ..
LINGUAS   := $(shell grep -v '^\#' LINGUAS 2>/dev/null)
POTFILES  := $(shell grep -v '^\#' POTFILES 2>/dev/null)

.PHONY: all pot new update mo install clean

all: mo

pot:
	cd $(ROOT) && xgettext --from-code=UTF-8 --language=C \
		--keyword=_ --keyword=N_ --add-comments=TRANSLATORS: \
		--package-name=AuralisOS \
		--msgid-bugs-address=https://github.com/Swatikantamishra8/AuralisOS/issues \
		-o po/$(DOMAIN).pot $(POTFILES)

new:
	@test -n "$(LANG_CODE)" || { echo "Usage: make -C po new LANG_CODE=<code>"; exit 1; }
	msginit --no-translator --locale=$(LANG_CODE) --input=$(DOMAIN).pot --output-file=$(LANG_CODE).po
	@grep -qx '$(LANG_CODE)' LINGUAS || echo '$(LANG_CODE)' >> LINGUAS

update: pot
	@for l in $(LINGUAS); do \
		echo "[*] $$l"; msgmerge --update --backup=none $$l.po $(DOMAIN).pot || exit 1; \
	done

mo:
	@for l in $(LINGUAS); do \
		mkdir -p build/$$l/LC_MESSAGES; \
		msgfmt --check --statistics -o build/$$l/LC_MESSAGES/$(DOMAIN).mo $$l.po || exit 1; \
	done

install: mo
	@for l in $(LINGUAS); do \
		install -D -m 644 build/$$l/LC_MESSAGES/$(DOMAIN).mo \
			$(DESTDIR)$(LOCALEDIR)/$$l/LC_MESSAGES/$(DOMAIN).mo; \
	done

clean:
	rm -rf build
