import {createApp} from '@/package';
import {initTheme} from '@/utils/theme';
initTheme();
localStorage.setItem('useStats', '0');
if (!localStorage.getItem('lang')) localStorage.setItem('lang', 'zh');
createApp({initBaiduTongji: false, initUmeng: false, initClarity: false});
