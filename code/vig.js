// Author: Amer Karim
function vig(t,k,d){let o="",j=0;for(const ch of t){if(/[A-Za-z]/.test(ch)){const b=ch<'a'?65:97,s=(k[j%k.length].toUpperCase().charCodeAt(0)-65)*d;o+=String.fromCharCode(((ch.charCodeAt(0)-b+s)%26+26)%26+b);j++}else o+=ch}return o}
const m="Every day with you feels like the best day of my life.",e=vig(m,"HEART",1);console.log(e);console.log(vig(e,"HEART",-1)===m);
