package com.macromedia.flash;

/** Operand contract of automatic root byte queries; not an Applet test. */
public final class Flash5RootBytesStackTest {
    static void check(boolean condition) { if (!condition) throw new RuntimeException("root bytes stack"); }
    static byte[] empty={};
    static Flash5ActionStack setup(byte[] count,byte[] method,boolean root) {
        Flash5ActionStack s=new Flash5ActionStack(5,16,root);
        byte[] name={0,95,114,111,111,116,0};
        check(s.apply(150,count,0,count.length));
        check(s.apply(150,name,0,name.length)); check(s.apply(28,empty,0,0));
        check(s.apply(150,method,0,method.length)); return s;
    }
    public static void main(String[] args) {
        byte[] zero={7,0,0,0,0}, one={7,1,0,0,0};
        byte[] loaded={0,103,101,116,66,121,116,101,115,76,111,97,100,101,100,0};
        byte[] total={0,71,69,84,66,89,84,69,83,84,79,84,65,76,0};
        byte[] other={0,103,101,116,66,121,116,101,115,70,111,114,103,101,100,0};
        Flash5ActionStack s=setup(zero,loaded,true);
        check(s.rootBytesCall(0) && !s.rootBytesTotalCall(0) && !s.rootBytesCall(1)); s.commitRootBytes(2418588);
        check(s.size()==1 && s.type(0)==7 && s.first(0)==2418588 && s.second(0)==0);
        s=setup(zero,total,true);check(s.rootBytesCall(0) && s.rootBytesTotalCall(0) && !s.rootBytesTotalCall(1));s.commitRootBytes(0);
        check(s.size()==1 && s.type(0)==7 && s.first(0)==0);
        s=setup(one,loaded,true);check(!s.rootBytesCall(0) && s.size()==3 && s.first(0)==1);
        s=setup(zero,other,true);check(!s.rootBytesCall(0) && s.size()==3 && s.stringByte(2,8)=='F');
        s=new Flash5ActionStack(5,8,false);check(!s.rootBytesCall(0));
        System.out.println("loaded total case and refusals");
    }
}
