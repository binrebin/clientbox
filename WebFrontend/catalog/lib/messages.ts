import type { Locale } from "./i18n";

// TODO(native review): hi, ta and ml strings need review by native speakers before launch.
export type Messages = {
  siteName: string;
  tagline: string;
  intro: string;
  shops: string;
  howTitle: string;
  rating: string;
  calls: string;
  scoreNote: string;
  newShop: string;
  resolved: string;
  closeTime: string;
  hours: string;
  call: string;
  languages: string;
  updated: string;
  sampleNotice: string;
  callNotice: string;
  callUnavailable: string;
  dialWithin: string;
  linesBusy: string;
  openAndroid: string;
  openApple: string;
  appHint: string;
  getApp: string;
  faq: { q: string; a: string }[];
};

export const MESSAGES: Record<Locale, Messages> = {
  en: {
    siteName: "GloveBox",
    tagline: "Shop ratings from real phone calls",
    intro: "A rating here can only come from a phone call that reached the shop's line. Each phone number gets one vote per shop.",
    shops: "Shops",
    howTitle: "How ratings work",
    rating: "Rating",
    calls: "verified callers",
    newShop: "New: not enough ratings yet",
    resolved: "Complaints resolved",
    closeTime: "Typical time to close a complaint",
    hours: "hours",
    call: "Call this shop",
    languages: "Languages",
    updated: "Updated",
    sampleNotice: "Sample data. These shops and ratings are not real.",
    scoreNote: "Score calculated by AI from what callers said",
    callNotice: "This opens your phone's dialer. The call is recorded to help the shop serve you. You will not be asked for stars: what you say you liked or disliked may count toward the shop's public score. The shop owner hears your feedback without your name or number. Recordings are never shown publicly.",
    callUnavailable: "Calling is not available for this shop yet.",
    dialWithin: "Start the call within 30 seconds.",
    linesBusy: "All lines are busy. Try again in a minute.",
    openAndroid: "Call with the Android app",
    openApple: "Call with the Apple app",
    appHint: "Needs the GloveBox app on your phone. In the app you can also leave a voice message and find rated shops near you.",
    getApp: "Get the app",
    faq: [
      { q: "Who can rate a shop?", a: "Only someone who has called the shop's line. There is no form for typing a review." },
      { q: "What if the same number calls many times?", a: "It still counts as one vote for that shop. Recent calls count more than old ones." },
      { q: "How is the score calculated?", a: "Callers are not asked to give stars. Software reads the words of each call, finds what the caller liked and disliked, and calculates a score from 1 to 5. Suggestions go to the shop owner and do not change the score. The software can misunderstand speech." },
      { q: "When does a shop get a public rating?", a: "After at least 5 different callers have clearly said something they liked or disliked. Calls that only ask a question, such as price or opening time, do not count." },
      { q: "Can a shop delete or edit its rating?", a: "No. Paying the platform does not change ratings or ranking." },
      { q: "Are call recordings public?", a: "No. Recordings and transcripts are never shown publicly." },
    ],
  },
  hi: {
    siteName: "GloveBox",
    tagline: "असली फ़ोन कॉल से बनी दुकान रेटिंग",
    intro: "यहाँ रेटिंग केवल उस फ़ोन कॉल से बनती है जो दुकान की लाइन पर आई हो। हर फ़ोन नंबर को हर दुकान के लिए एक वोट मिलता है।",
    shops: "दुकानें",
    howTitle: "रेटिंग कैसे बनती है",
    rating: "रेटिंग",
    calls: "सत्यापित कॉलर",
    newShop: "नई: अभी पर्याप्त रेटिंग नहीं हैं",
    resolved: "सुलझाई गई शिकायतें",
    closeTime: "शिकायत बंद होने का सामान्य समय",
    hours: "घंटे",
    call: "दुकान को कॉल करें",
    languages: "भाषाएँ",
    updated: "अद्यतन",
    sampleNotice: "नमूना डेटा। ये दुकानें और रेटिंग असली नहीं हैं।",
    scoreNote: "कॉलर की बातों से AI द्वारा निकाला गया स्कोर",
    callNotice: "इससे आपके फ़ोन का डायलर खुलेगा। दुकान आपकी बेहतर सेवा कर सके, इसलिए कॉल रिकॉर्ड की जाती है। आपसे स्टार नहीं माँगे जाएँगे: आपको क्या पसंद या नापसंद आया, यह दुकान के सार्वजनिक स्कोर में गिना जा सकता है। दुकान मालिक आपकी राय आपके नाम या नंबर के बिना सुनता है। रिकॉर्डिंग कभी सार्वजनिक नहीं की जाती।",
    callUnavailable: "इस दुकान के लिए कॉल सुविधा अभी उपलब्ध नहीं है।",
    dialWithin: "30 सेकंड के भीतर कॉल शुरू करें।",
    linesBusy: "सभी लाइनें व्यस्त हैं। एक मिनट बाद फिर कोशिश करें।",
    openAndroid: "Android ऐप से कॉल करें",
    openApple: "Apple ऐप से कॉल करें",
    appHint: "इनके लिए आपके फ़ोन में GloveBox ऐप होना चाहिए। ऐप में आप वॉइस मैसेज भी छोड़ सकते हैं और पास की रेटिंग वाली दुकानें खोज सकते हैं।",
    getApp: "ऐप पाएँ",
    faq: [
      { q: "दुकान को रेटिंग कौन दे सकता है?", a: "केवल वही जिसने दुकान की लाइन पर कॉल किया हो। लिखकर रिव्यू देने का कोई फ़ॉर्म नहीं है।" },
      { q: "अगर एक ही नंबर कई बार कॉल करे तो?", a: "उस दुकान के लिए वह एक ही वोट गिना जाता है। हाल की कॉल का महत्व पुरानी से अधिक होता है।" },
      { q: "स्कोर कैसे निकाला जाता है?", a: "कॉलर से स्टार देने को नहीं कहा जाता। सॉफ़्टवेयर हर कॉल के शब्दों से पता करता है कि कॉलर को क्या पसंद और नापसंद आया, और 1 से 5 तक का स्कोर निकालता है। सुझाव दुकान मालिक तक पहुँचते हैं और स्कोर नहीं बदलते। सॉफ़्टवेयर बोली गई बात को गलत समझ सकता है।" },
      { q: "दुकान की सार्वजनिक रेटिंग कब दिखती है?", a: "जब कम से कम 5 अलग-अलग कॉलर साफ़ बताएँ कि उन्हें क्या पसंद या नापसंद आया। केवल सवाल वाली कॉल, जैसे दाम या खुलने का समय, नहीं गिनी जातीं।" },
      { q: "क्या दुकान अपनी रेटिंग हटा या बदल सकती है?", a: "नहीं। प्लेटफ़ॉर्म को भुगतान करने से रेटिंग या क्रम नहीं बदलता।" },
      { q: "क्या कॉल रिकॉर्डिंग सार्वजनिक होती हैं?", a: "नहीं। रिकॉर्डिंग और ट्रांसक्रिप्ट कभी सार्वजनिक नहीं दिखाए जाते।" },
    ],
  },
  ta: {
    siteName: "GloveBox",
    tagline: "உண்மையான தொலைபேசி அழைப்புகளிலிருந்து கடை மதிப்பீடுகள்",
    intro: "கடையின் எண்ணுக்கு வந்த அழைப்பிலிருந்து மட்டுமே இங்கு மதிப்பீடு உருவாகும். ஒவ்வொரு தொலைபேசி எண்ணுக்கும் ஒரு கடைக்கு ஒரு வாக்கு.",
    shops: "கடைகள்",
    howTitle: "மதிப்பீடுகள் எப்படி கணக்கிடப்படுகின்றன",
    rating: "மதிப்பீடு",
    calls: "சரிபார்க்கப்பட்ட அழைப்பாளர்கள்",
    newShop: "புதியது: போதுமான மதிப்பீடுகள் இன்னும் இல்லை",
    resolved: "தீர்க்கப்பட்ட புகார்கள்",
    closeTime: "புகாரை முடிக்க வழக்கமாக ஆகும் நேரம்",
    hours: "மணி நேரம்",
    call: "கடையை அழைக்கவும்",
    languages: "மொழிகள்",
    updated: "புதுப்பிக்கப்பட்டது",
    sampleNotice: "மாதிரித் தரவு. இந்தக் கடைகளும் மதிப்பீடுகளும் உண்மையானவை அல்ல.",
    scoreNote: "அழைப்பாளர்கள் சொன்னதிலிருந்து AI கணக்கிட்ட மதிப்பெண்",
    callNotice: "இது உங்கள் தொலைபேசியின் டயலரைத் திறக்கும். கடை உங்களுக்குச் சிறப்பாகச் சேவை செய்ய அழைப்பு பதிவு செய்யப்படுகிறது. உங்களிடம் நட்சத்திர மதிப்பீடு கேட்கப்படாது: உங்களுக்குப் பிடித்தது அல்லது பிடிக்காதது என நீங்கள் சொல்வது கடையின் பொது மதிப்பெண்ணில் சேர்க்கப்படலாம். கடை உரிமையாளர் உங்கள் பெயர் அல்லது எண் இல்லாமல் உங்கள் கருத்தைக் கேட்பார். பதிவுகள் பொதுவில் காட்டப்படாது.",
    callUnavailable: "இந்தக் கடைக்கு அழைப்பு வசதி இன்னும் இல்லை.",
    dialWithin: "30 விநாடிகளுக்குள் அழைப்பைத் தொடங்கவும்.",
    linesBusy: "அனைத்து இணைப்புகளும் பயன்பாட்டில் உள்ளன. ஒரு நிமிடம் கழித்து மீண்டும் முயற்சிக்கவும்.",
    openAndroid: "Android செயலி மூலம் அழைக்கவும்",
    openApple: "Apple செயலி மூலம் அழைக்கவும்",
    appHint: "இவற்றுக்கு உங்கள் தொலைபேசியில் GloveBox செயலி தேவை. செயலியில் குரல் செய்தியும் விடலாம், அருகிலுள்ள மதிப்பிடப்பட்ட கடைகளையும் தேடலாம்.",
    getApp: "செயலியைப் பெறுங்கள்",
    faq: [
      { q: "கடையை யார் மதிப்பிடலாம்?", a: "கடையின் எண்ணுக்கு அழைத்தவர் மட்டுமே. எழுதி மதிப்புரை தரும் படிவம் இல்லை." },
      { q: "ஒரே எண் பலமுறை அழைத்தால்?", a: "அந்தக் கடைக்கு அது ஒரே வாக்காகவே கணக்கிடப்படும். பழைய அழைப்புகளை விட சமீபத்தியவற்றுக்கு அதிக எடை." },
      { q: "மதிப்பெண் எப்படி கணக்கிடப்படுகிறது?", a: "அழைப்பாளர்களிடம் நட்சத்திரம் கேட்கப்படுவதில்லை. ஒவ்வொரு அழைப்பின் சொற்களிலிருந்து அழைப்பாளருக்கு என்ன பிடித்தது, என்ன பிடிக்கவில்லை என்பதை மென்பொருள் கண்டறிந்து 1 முதல் 5 வரை மதிப்பெண் கணக்கிடுகிறது. பரிந்துரைகள் கடை உரிமையாளருக்குச் செல்லும்; அவை மதிப்பெண்ணை மாற்றாது. மென்பொருள் பேச்சைத் தவறாகப் புரிந்துகொள்ளக்கூடும்." },
      { q: "கடைக்கு பொது மதிப்பீடு எப்போது கிடைக்கும்?", a: "குறைந்தது 5 வெவ்வேறு அழைப்பாளர்கள் தங்களுக்குப் பிடித்தது அல்லது பிடிக்காதது என்ன என்று தெளிவாகச் சொன்ன பிறகு. விலை அல்லது திறக்கும் நேரம் போன்ற கேள்வி மட்டும் கேட்கும் அழைப்புகள் கணக்கில் வராது." },
      { q: "கடை தன் மதிப்பீட்டை நீக்கவோ மாற்றவோ முடியுமா?", a: "முடியாது. தளத்துக்குப் பணம் செலுத்துவது மதிப்பீட்டையோ வரிசையையோ மாற்றாது." },
      { q: "அழைப்புப் பதிவுகள் பொதுவில் தெரியுமா?", a: "இல்லை. பதிவுகளும் எழுத்து வடிவங்களும் பொதுவில் காட்டப்படுவதில்லை." },
    ],
  },
  ml: {
    siteName: "GloveBox",
    tagline: "യഥാർത്ഥ ഫോൺ കോളുകളിൽ നിന്നുള്ള കട റേറ്റിംഗ്",
    intro: "കടയുടെ നമ്പറിലേക്ക് വന്ന ഫോൺ കോളിൽ നിന്ന് മാത്രമേ ഇവിടെ റേറ്റിംഗ് ഉണ്ടാകൂ. ഓരോ ഫോൺ നമ്പറിനും ഒരു കടയ്ക്ക് ഒരു വോട്ട്.",
    shops: "കടകൾ",
    howTitle: "റേറ്റിംഗ് എങ്ങനെ കണക്കാക്കുന്നു",
    rating: "റേറ്റിംഗ്",
    calls: "സ്ഥിരീകരിച്ച വിളിച്ചവർ",
    newShop: "പുതിയത്: ആവശ്യത്തിന് റേറ്റിംഗ് ആയിട്ടില്ല",
    resolved: "പരിഹരിച്ച പരാതികൾ",
    closeTime: "ഒരു പരാതി തീർക്കാൻ സാധാരണ എടുക്കുന്ന സമയം",
    hours: "മണിക്കൂർ",
    call: "കടയിലേക്ക് വിളിക്കുക",
    languages: "ഭാഷകൾ",
    updated: "പുതുക്കിയത്",
    sampleNotice: "സാമ്പിൾ ഡാറ്റ. ഈ കടകളും റേറ്റിംഗുകളും യഥാർത്ഥമല്ല.",
    scoreNote: "വിളിച്ചവർ പറഞ്ഞതിൽ നിന്ന് AI കണക്കാക്കിയ സ്കോർ",
    callNotice: "ഇത് നിങ്ങളുടെ ഫോണിലെ ഡയലർ തുറക്കും. കടയ്ക്ക് നിങ്ങളെ നന്നായി സേവിക്കാൻ കോൾ റെക്കോർഡ് ചെയ്യുന്നു. നിങ്ങളോട് സ്റ്റാർ റേറ്റിംഗ് ചോദിക്കില്ല: നിങ്ങൾക്ക് ഇഷ്ടപ്പെട്ടതോ ഇഷ്ടപ്പെടാത്തതോ ആയി പറയുന്നത് കടയുടെ പൊതു സ്കോറിൽ ഉൾപ്പെടാം. നിങ്ങളുടെ പേരോ നമ്പറോ ഇല്ലാതെയാണ് കടയുടമ നിങ്ങളുടെ അഭിപ്രായം കേൾക്കുന്നത്. റെക്കോർഡിംഗുകൾ ഒരിക്കലും പരസ്യമായി കാണിക്കില്ല.",
    callUnavailable: "ഈ കടയിലേക്ക് ഇപ്പോൾ വിളിക്കാൻ കഴിയില്ല.",
    dialWithin: "30 സെക്കൻഡിനുള്ളിൽ കോൾ തുടങ്ങുക.",
    linesBusy: "എല്ലാ ലൈനുകളും തിരക്കിലാണ്. ഒരു മിനിറ്റിന് ശേഷം വീണ്ടും ശ്രമിക്കുക.",
    openAndroid: "Android ആപ്പ് വഴി വിളിക്കുക",
    openApple: "Apple ആപ്പ് വഴി വിളിക്കുക",
    appHint: "ഇവയ്ക്ക് നിങ്ങളുടെ ഫോണിൽ GloveBox ആപ്പ് വേണം. ആപ്പിൽ വോയ്സ് മെസേജ് അയയ്ക്കാനും അടുത്തുള്ള റേറ്റിംഗുള്ള കടകൾ കണ്ടെത്താനും കഴിയും.",
    getApp: "ആപ്പ് നേടുക",
    faq: [
      { q: "ആർക്കാണ് കടയെ റേറ്റ് ചെയ്യാൻ കഴിയുക?", a: "കടയുടെ നമ്പറിലേക്ക് വിളിച്ചവർക്ക് മാത്രം. എഴുതി റിവ്യൂ നൽകാൻ ഫോം ഇല്ല." },
      { q: "ഒരേ നമ്പർ പലതവണ വിളിച്ചാൽ?", a: "ആ കടയ്ക്ക് അത് ഒരു വോട്ട് ആയി മാത്രമേ കണക്കാക്കൂ. പഴയ കോളുകളേക്കാൾ പുതിയവയ്ക്ക് കൂടുതൽ പ്രാധാന്യം." },
      { q: "സ്കോർ എങ്ങനെ കണക്കാക്കുന്നു?", a: "വിളിക്കുന്നവരോട് സ്റ്റാർ ചോദിക്കുന്നില്ല. ഓരോ കോളിലെയും വാക്കുകളിൽ നിന്ന് വിളിച്ചയാൾക്ക് എന്ത് ഇഷ്ടപ്പെട്ടു, എന്ത് ഇഷ്ടപ്പെട്ടില്ല എന്ന് സോഫ്റ്റ്‌വെയർ കണ്ടെത്തി 1 മുതൽ 5 വരെ സ്കോർ കണക്കാക്കുന്നു. നിർദ്ദേശങ്ങൾ കടയുടമയിൽ എത്തും; അവ സ്കോർ മാറ്റില്ല. സോഫ്റ്റ്‌വെയർ സംസാരം തെറ്റായി മനസ്സിലാക്കാം." },
      { q: "കടയ്ക്ക് പൊതു റേറ്റിംഗ് എപ്പോൾ ലഭിക്കും?", a: "കുറഞ്ഞത് 5 വ്യത്യസ്ത ആളുകൾ തങ്ങൾക്ക് ഇഷ്ടപ്പെട്ടതോ ഇഷ്ടപ്പെടാത്തതോ വ്യക്തമായി പറഞ്ഞ ശേഷം. വിലയോ തുറക്കുന്ന സമയമോ പോലുള്ള ചോദ്യം മാത്രമുള്ള കോളുകൾ എണ്ണില്ല." },
      { q: "കടയ്ക്ക് റേറ്റിംഗ് നീക്കാനോ മാറ്റാനോ കഴിയുമോ?", a: "ഇല്ല. പ്ലാറ്റ്ഫോമിന് പണം നൽകുന്നത് റേറ്റിംഗോ ക്രമമോ മാറ്റില്ല." },
      { q: "കോൾ റെക്കോർഡിംഗുകൾ പരസ്യമാണോ?", a: "അല്ല. റെക്കോർഡിംഗുകളും ട്രാൻസ്ക്രിപ്റ്റുകളും ഒരിക്കലും പരസ്യമായി കാണിക്കില്ല." },
    ],
  },
};
