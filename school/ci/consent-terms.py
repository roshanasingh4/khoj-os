"""The school dashboard's consent and notice texts must name the parent or lawful guardian in the setup consent
   screen's own words, in every language.
   For each locale, TERMS holds the phrase (cut before any case ending, so plural and dative forms still match). The
   check fails if the phrase is not in that locale's setup consent lines (web/www/setup/i18n/<lang>.json
   privacy.consent.home or privacy.readFirst), or if any of KEYS in school/i18n/<lang>.json lacks it.
   python3 -I school/ci/consent-terms.py <repo root>"""
import json, sys

KEYS = ['impact.notice', 'impact.notice.how', 'impact.notice.given', 'err.impactnotice',
        'photos.on.lead', 'photos.notice']
SETUP_KEYS = ['privacy.consent.home', 'privacy.readFirst']
# en: the school text says "lawful guardian" (the DPDP Act's term); the setup screen says "guardian", so only that
# word is matched against setup.
TERMS = {
    'en': ('lawful guardian', 'guardian'),
    'hi': ('माता-पिता या कानूनी संरक्षक', None),
    'mr': ('आई, वडील किंवा कायदेशीर पालक', None),
    'bn': ('বাবা-মা বা আইনি অভিভাবক', None),
    'ta': ('பெற்றோர் அல்லது சட்டப்படியான பாதுகாவல', None),
    'te': ('తల్లిదండ్రులు లేదా చట్టపరమైన సంరక్షకు', None),
    'gu': ('માતા, પિતા કે કાયદેસર વાલી', None),
    'kn': ('ಪೋಷಕರು ಅಥವಾ ಕಾನೂನುಬದ್ಧ ಪಾಲಕರ', None),
}


def check(root, terms=TERMS):
    bad = []
    for lang, (term, setup_term) in terms.items():
        setup = json.load(open(f'{root}/web/www/setup/i18n/{lang}.json', encoding='utf-8'))
        school = json.load(open(f'{root}/school/i18n/{lang}.json', encoding='utf-8'))
        want = setup_term or term
        if not any(want in setup.get(k, '') for k in SETUP_KEYS):
            bad.append(f'{lang}: "{want}" is not in the setup consent lines {SETUP_KEYS}; update TERMS to the setup wording')
        for k in KEYS:
            text = school.get(k)
            if not text:
                bad.append(f'{lang}: school key {k} missing')
            elif term not in text:
                bad.append(f'{lang}: school {k} does not name the parent or lawful guardian ("{term}"): {text}')
    return bad


if __name__ == '__main__':
    bad = check(sys.argv[1])
    for b in bad:
        print(f'::error::{b}')
    if bad:
        sys.exit(1)
    print(f'{len(TERMS)} languages x {len(KEYS)} school consent keys name the parent or lawful guardian as setup does')
