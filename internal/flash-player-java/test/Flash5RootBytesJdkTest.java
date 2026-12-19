package com.macromedia.flash;

import java.lang.reflect.Field;
import java.lang.reflect.InvocationTargetException;
import java.lang.reflect.Method;
import java.nio.file.Files;
import java.nio.file.Paths;
import sun.misc.Unsafe;

/** Real SWF loader and action-prefix integration. Test-only Unsafe holders;
 * does not initialize an Applet, play the movie, or perform device audio. */
public final class Flash5RootBytesJdkTest {
    static Unsafe u;
    static Method action;
    static Field context;
    static final int OFFSET=1966-8;
    static void check(boolean value,String message) { if (!value) throw new AssertionError(message); }
    static Flash load(byte[] movie,int amount) throws Exception {
        Flash owner=(Flash)u.allocateInstance(Flash.class);
        ScriptPlayer player=(ScriptPlayer)u.allocateInstance(ScriptPlayer.class);
        Sound sound=(Sound)u.allocateInstance(Sound.class);
        owner.\u00f0=player; owner.\u0150=new Semaphore(true);
        player.\u0135=sound; player.\u0138=true;
        player.\u012e=new byte[8]; player.\u0127=-1;
        player.\u012f=true; player.\u00ef=new Semaphore(false);
        player.\u013a(movie,amount); // actual original, unchanged streaming loader
        check(player.\u00c1!=null && player.\u012c==5,"original header parsed");
        player.\u0132=new int[]{OFFSET}; player.\u0133=1;
        return owner;
    }
    static boolean invoke(Flash owner) throws Exception {
        try { action.invoke(owner,0); return true; }
        catch (InvocationTargetException ex) {
            if (ex.getCause() instanceof IllegalStateException) return false;
            throw ex;
        }
    }
    static Flash5ActionStack stack(Flash f) throws Exception {
        return ((Flash5AutomaticContext)context.get(f)).stack();
    }
    static void loadFailure(Flash owner) throws Exception {
        ScriptPlayer p=owner.\u00f0;
        check(!invoke(owner),"incomplete snapshot accepted");
        Flash5ActionStack s=stack(owner);
        check(s.size()==4 && s.type(0)==0 && s.type(1)==6 && s.type(2)==10 &&
            s.type(3)==0 && s.stringLength(3)==14 && s.stringByte(3,0)=='g',
            "refusal changed call operands");
        check(!owner.\u0150.\u0182() && !p.\u0138 && ((Sound)p.\u0135).__flash5Idle(),
            "preceding stop missing");
    }
    public static void main(String[] args) throws Exception {
        Field f=Unsafe.class.getDeclaredField("theUnsafe");f.setAccessible(true);u=(Unsafe)f.get(null);
        action=Flash.class.getDeclaredMethod("\u014d",int.class);action.setAccessible(true);
        context=Flash.class.getDeclaredField("__flash5Context");context.setAccessible(true);
        byte[] swf=Files.readAllBytes(Paths.get(args[0]));
        check(swf.length==2418588 && (swf[1966+115]&255)==82 && (swf[1966+136]&255)==82,
            "unexpected original action body");
        Flash full=load(swf,swf.length);
        ScriptPlayer p=full.\u00f0;
        check(p.\u0126==swf.length-8 && p.\u0127==swf.length-8,"loader counters");
        // End after two unchanged original root queries. Test harness changes
        // one byte AFTER the original prefix, not the source or call bytes.
        p.\u00c1[OFFSET+137]=0;
        check(invoke(full),"complete real action prefix refused");
        Flash5ActionStack s=stack(full);
        check(s.size()==3 && s.type(0)==0 && s.type(1)==7 && s.first(1)==swf.length &&
            s.type(2)==7 && s.first(2)==swf.length,"complete original query result");
        check(!full.\u0150.\u0182() && !p.\u0138,"original root stop");
        System.out.println("original loaded and total equal actual FWS length");

        Flash partial=load(swf,2200);
        loadFailure(partial);
        System.out.println("incomplete loaded-byte query refuses without consuming operands");

        // The full file size is already in the original FWS header. Test a
        // separate total query on an actually partial original-loader state;
        // the unmodified action prefix calls getBytesLoaded first and thus
        // cannot reach its later total query until that loaded call succeeds.
        Flash early=load(swf,2200); ScriptPlayer ep=early.\u00f0;
        check(ep.\u0126>0 && ep.\u0126<ep.\u0127,"not a partial loader state");
        Flash5AutomaticContext ec=Flash5AutomaticContext.update(null,ep);
        Flash5ActionStack es=ec.stack(); byte[] zero={7,0,0,0,0}, empty={},
            root={0,95,114,111,111,116,0},
            total={0,103,101,116,66,121,116,101,115,84,111,116,97,108,0};
        check(es.apply(150,zero,0,zero.length) && es.apply(150,root,0,root.length) &&
            es.apply(28,empty,0,0) && es.apply(150,total,0,total.length),"prepare total");
        int received=ep.\u0126;
        for (int mode=0;mode<6;mode++) {
            if (mode==0) ep.\u0126=-1;
            if (mode==1) ep.\u0126=ep.\u0127+1;
            if (mode==2) ep.\u012e[4]^=1;
            if (mode==3) ep.\u012e[0]=67;
            if (mode==4) ep.\u0125=1;
            if (mode==5) ep.\u012d=7;
            check(!ec.callRootMethod(early,0) && es.size()==3 && es.type(2)==0 &&
                es.stringByte(2,0)=='g',"inconsistent total changed operands");
            ep.\u0126=received; ep.\u012e[0]=70; ep.\u012e[4]=swf[4];
            ep.\u0125=0; ep.\u012d=8;
        }
        check(ec.callRootMethod(early,0) && es.size()==1 && es.type(0)==7 &&
            es.first(0)==swf.length,"partial loader total query");
        System.out.println("partial original loader reports total FWS bytes; invalid states refuse intact");

        for (int mode=0;mode<5;mode++) {
            Flash invalid=load(swf,swf.length); p=invalid.\u00f0;
            if (mode==0) p.\u0125=1;                 // original loader reports error
            if (mode==1) p.\u012e[4]^=1;            // header declaration mismatch
            if (mode==2) p.\u012e[0]=67;            // not FWS
            if (mode==3) p.\u012d=7;                // incomplete header
            if (mode==4) p.\u0127--;                // body size inconsistent
            loadFailure(invalid);
        }
        System.out.println("corrupt or inconsistent complete snapshots refuse intact");
    }
}
