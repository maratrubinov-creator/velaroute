pub fn should_resume(state:i32,exiting:bool,changing:bool)->bool{
    matches!(state,2|4..=7)&&!exiting&&!changing
}
pub fn should_start(login:bool,resume:bool,state:i32,exiting:bool)->bool{
    (login||resume)&&state==1&&!exiting
}
#[cfg(test)]
mod tests{
    use super::*;
    #[test]
    fn wake_after_manual_stop(){
        assert!(!should_resume(1,false,false));
        assert!(!should_resume(4,false,true));
        assert!(!should_resume(6,true,false));
        assert!(!should_start(false,false,1,false));
        assert!(should_resume(6,false,false));

    }
    #[test]
    fn start_only_with_saved_idle_profile(){
        for code in [0,2,3,4,5,6,7,13]{
            assert!(!should_start(true,true,code,false));
        }
        assert!(should_start(false,true,1,false));
        assert!(should_start(true,false,1,false));
        assert!(!should_start(true,true,1,true));
    }
}
